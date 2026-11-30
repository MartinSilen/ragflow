package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net"
	"slices"
	"sync/atomic"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/permission"
)

type chatDiagnosticProgressKey struct{}

type chatDiagnosticProgress struct {
	latest atomic.Pointer[chatDiagnostic]
}

func rememberChatDiagnostic(ctx context.Context, diagnostic *chatDiagnostic) {
	progress, _ := ctx.Value(chatDiagnosticProgressKey{}).(*chatDiagnosticProgress)
	if progress == nil || diagnostic == nil {
		return
	}
	snapshot := *diagnostic
	if snapshot.evidence != nil {
		evidence := *snapshot.evidence
		snapshot.evidence = &evidence
	}
	progress.latest.Store(&snapshot)
}

func classifyDiagnosticModelFailure(err error) string {
	var timeout net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()) {
		return "model_timeout"
	}
	return "model_error"
}

type diagnosticChunk struct {
	ID           string   `json:"id,omitempty"`
	DocumentID   string   `json:"document_id,omitempty"`
	DatasetID    string   `json:"dataset_id,omitempty"`
	DocumentName string   `json:"document_name,omitempty"`
	Content      string   `json:"content,omitempty"`
	Similarity   *float64 `json:"similarity,omitempty"`
	Restricted   bool     `json:"restricted,omitempty"`
}

type chatDiagnosticEvidence struct {
	SearchChunks *[]diagnosticChunk `json:"search_chunks,omitempty"`
	PromptChunks *[]diagnosticChunk `json:"prompt_chunks,omitempty"`
}

func captureDiagnosticChunk(chunk map[string]interface{}) diagnosticChunk {
	id := func(keys ...string) string {
		for _, key := range keys {
			if value := common.FirstEngineString(chunk[key]); value != "" {
				return value
			}
		}
		return ""
	}
	result := diagnosticChunk{
		ID:           id("chunk_id", "id"),
		DocumentID:   id("doc_id", "document_id"),
		DatasetID:    id("kb_id", "dataset_id"),
		DocumentName: id("docnm_kwd", "document_name", "document_keyword"),
		Content:      getMapString(chunk, "content_with_weight", "content"),
	}
	if similarity, ok := floatValue(chunk["similarity"]); ok && !math.IsInf(similarity, 0) && !math.IsNaN(similarity) {
		result.Similarity = &similarity
	}
	return result
}

// LoadQuestionDiagnostic reads a complete stored result for the protected system administrator API.
func LoadQuestionDiagnostic(ctx context.Context, sessionID, questionID string) (*QuestionDiagnostic, error) {
	record, err := dao.NewChatSessionDAO().GetQuestionDiagnostic(ctx, dao.DB, sessionID, questionID)
	if err != nil {
		return nil, err
	}
	return decodeQuestionDiagnosticRecord(record, sessionID, questionID)
}

func decodeQuestionDiagnosticRecord(record dao.QuestionDiagnosticRecord, sessionID, questionID string) (*QuestionDiagnostic, error) {
	result, err := DecodeQuestionDiagnostic(record.Summary, sessionID, questionID)
	if err != nil {
		return nil, err
	}
	if len(record.Evidence) > 0 {
		if err := json.Unmarshal(record.Evidence, &result.Evidence); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func restrictDiagnosticEvidence(ctx context.Context, diagnostic *QuestionDiagnostic) error {
	if diagnostic.Evidence == nil {
		return nil
	}
	stages := []*[]diagnosticChunk{diagnostic.Evidence.SearchChunks, diagnostic.Evidence.PromptChunks}
	var candidates []string
	for _, stage := range stages {
		if stage == nil {
			continue
		}
		for _, chunk := range *stage {
			if chunk.DocumentID != "" {
				candidates = append(candidates, chunk.DocumentID)
			}
		}
	}

	readable := make(map[string]bool)
	if len(candidates) > 0 && len(diagnostic.Scope.DatasetIDs) > 0 {
		ids, err := permission.ListReadableDocumentIDs(ctx, dao.DB, diagnostic.Scope.DatasetIDs, uniqueNonEmptyStrings(candidates))
		if err != nil {
			return err
		}
		for _, id := range ids {
			readable[id] = true
		}
	}
	for _, stage := range stages {
		if stage == nil {
			continue
		}
		for i, chunk := range *stage {
			isDatasetProduct := chunk.DocumentID != "" && chunk.DocumentID == chunk.DatasetID && slices.Contains(diagnostic.Scope.DatasetIDs, chunk.DatasetID)
			if !readable[chunk.DocumentID] && !isDatasetProduct {
				(*stage)[i] = diagnosticChunk{Restricted: true}
			}
		}
	}
	return nil
}
