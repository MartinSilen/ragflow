package service

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/permission"
	permissionresponse "ragflow/internal/permission/response"
)

type chatDiagnosticKey struct{}

type chatDiagnostic struct {
	evidence            *chatDiagnosticEvidence
	Scope               chatDiagnosticScope `json:"scope"`
	Search              string              `json:"search"`
	SearchDocumentCount *int                `json:"search_document_count,omitempty"`
	SearchChunks        int                 `json:"search_chunks"`
	SelectedChunks      int                 `json:"selected_chunks"`
	ExpectedChunks      int                 `json:"selected_expected_chunks"`
	Answer              string              `json:"answer"`
	ModelFailure        string              `json:"model_failure,omitempty"`
}

type QuestionDiagnostic struct {
	SessionID  string                  `json:"session_id"`
	QuestionID string                  `json:"question_id"`
	Finding    string                  `json:"finding"`
	Evidence   *chatDiagnosticEvidence `json:"evidence,omitempty"`
	chatDiagnostic
}

// DecodeQuestionDiagnostic builds the API result from a stored question snapshot.
func DecodeQuestionDiagnostic(raw json.RawMessage, sessionID, questionID string) (*QuestionDiagnostic, error) {
	var diagnostic chatDiagnostic
	if err := json.Unmarshal(raw, &diagnostic); err != nil {
		return nil, err
	}
	return &QuestionDiagnostic{
		SessionID: sessionID, QuestionID: questionID, Finding: diagnostic.finding(),
		chatDiagnostic: diagnostic,
	}, nil
}

func withAgenticDiagnostic(ctx context.Context, chat *entity.Chat, results <-chan AsyncChatResult) <-chan AsyncChatResult {
	if enabled, _ := ctx.Value(chatDiagnosticKey{}).(bool); !enabled || results == nil {
		return results
	}
	var datasetIDs []string
	for _, raw := range chat.KBIDs {
		if id, ok := raw.(string); ok && id != "" {
			datasetIDs = append(datasetIDs, id)
		}
	}
	out := make(chan AsyncChatResult)
	go func() {
		defer close(out)
		for result := range results {
			if result.Final {
				result.diagnostic = &chatDiagnostic{
					Scope:  chatDiagnosticScope{DatasetIDs: datasetIDs, State: "unknown"},
					Search: "unknown",
				}
			}
			select {
			case out <- result:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func (d chatDiagnostic) finding() string {
	switch {
	case d.Search == "failed":
		return "search_failed"
	case d.ModelFailure != "":
		return d.ModelFailure
	case d.Scope.State == "empty" || d.Scope.State == "missing":
		return "no_document"
	case d.Scope.State == "indexing" || d.Scope.State == "unindexed":
		return "indexing_incomplete"
	case d.Search == "completed" && d.Scope.State == "indexed" && d.ExpectedChunks == 0:
		return "no_matching_chunk"
	case d.Search == "completed" && d.SearchChunks == 0 && len(d.Scope.ExpectedDocumentIDs) == 0:
		return "no_chunks_source_unknown"
	case d.SelectedChunks > 0 && d.Answer != "answered":
		return "no_answer_with_chunks"
	case d.Answer == "answered":
		return "answered"
	default:
		return "undetermined"
	}
}

// GetQuestionDiagnostic returns stored retrieval evidence after checking the session and dataset scope.
func (s *ChatSessionService) GetQuestionDiagnostic(ctx context.Context, chatID, sessionID, questionID string) (*QuestionDiagnostic, common.ErrorCode, error) {
	session, code, err := s.getReadableSession(ctx, chatID, sessionID, dao.ConversationHistoryOptions{NoHistory: true})
	if err != nil {
		return nil, code, err
	}
	if session.UserID == nil || *session.UserID != permission.UserIDFromContext(ctx) {
		return nil, common.CodeNotFound, errors.New("question diagnostics not found")
	}
	record, err := s.chatSessionDAO.GetQuestionDiagnostic(ctx, dao.DB, sessionID, questionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, common.CodeNotFound, errors.New("question diagnostics not found")
	}
	if err != nil {
		return nil, common.CodeServerError, err
	}
	diagnostic, err := decodeQuestionDiagnosticRecord(record, sessionID, questionID)
	if err != nil {
		return nil, common.CodeServerError, err
	}
	for _, datasetID := range diagnostic.Scope.DatasetIDs {
		if err := s.permissionChecker.CheckResource(ctx, permission.ResourceRef{Kind: permission.ResourceKindDataset, ID: datasetID}, permission.OperationRead); err != nil {
			code, hidden := permissionresponse.NormalizeHidden(err)
			return nil, code, hidden
		}
	}
	if ids := diagnostic.Scope.ReadableExpectedDocumentIDs; len(ids) > 0 {
		readable, err := permission.ListReadableDocumentIDs(ctx, dao.DB, diagnostic.Scope.DatasetIDs, ids)
		if err != nil {
			code, hidden := permissionresponse.NormalizeHidden(err)
			return nil, code, hidden
		}
		if len(readable) != len(ids) {
			return nil, common.CodeNotFound, errors.New("question diagnostics not found")
		}
	}
	if err := restrictDiagnosticEvidence(ctx, diagnostic); err != nil {
		code, hidden := permissionresponse.NormalizeHidden(err)
		return nil, code, hidden
	}
	return diagnostic, common.CodeSuccess, nil
}
