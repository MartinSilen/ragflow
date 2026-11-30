package service

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/permission"
)

func TestQuestionDiagnosticCountsPromptSelection(t *testing.T) {
	chunks := []map[string]interface{}{
		{"doc_id": "expected", "content_with_weight": ""},
		{"doc_id": "other", "content_with_weight": "First selected passage."},
		{"doc_id": "expected", "content_with_weight": "Passage outside the budget."},
	}
	diagnostic := chatDiagnostic{Scope: chatDiagnosticScope{ExpectedDocumentIDs: []string{"expected"}, State: "indexed"}, Search: "completed", SearchChunks: len(chunks)}
	blocks := (&ChatPipelineService{}).buildKnowledgePrompt(map[string]interface{}{"chunks": chunks}, 1, &diagnostic)
	if len(blocks) != 1 || diagnostic.SelectedChunks != 1 || diagnostic.ExpectedChunks != 0 || diagnostic.finding() != "no_matching_chunk" {
		t.Fatalf("blocks=%v, diagnostic=%+v", blocks, diagnostic)
	}
}

func TestQuestionDiagnosticKeepsStagesAcrossInterruptions(t *testing.T) {
	progress := &chatDiagnosticProgress{}
	ctx := context.WithValue(t.Context(), chatDiagnosticProgressKey{}, progress)
	hits := []diagnosticChunk{{ID: "hit", DocumentID: "doc", Content: "original search result"}}
	diagnostic := &chatDiagnostic{Search: "completed", evidence: &chatDiagnosticEvidence{SearchChunks: &hits}}
	rememberChatDiagnostic(ctx, diagnostic)

	// Building the prompt must not mutate the previous snapshot.
	previous := progress.latest.Load()
	(&ChatPipelineService{}).buildKnowledgePrompt(map[string]interface{}{"chunks": []map[string]interface{}{
		{"chunk_id": "selected", "doc_id": "doc", "content": "assembled context"},
	}}, 100, diagnostic)
	rememberChatDiagnostic(ctx, diagnostic)
	current := progress.latest.Load()
	if previous.evidence.PromptChunks != nil || !reflect.DeepEqual(*current.evidence.SearchChunks, hits) ||
		len(*current.evidence.PromptChunks) != 1 || (*current.evidence.PromptChunks)[0].Content != "assembled context" {
		t.Fatalf("inconsistent evidence snapshots: previous=%+v current=%+v", previous.evidence, current.evidence)
	}
}

func TestQuestionDiagnosticDistinguishesModelFailureAndTimeout(t *testing.T) {
	diagnostic := chatDiagnostic{Scope: chatDiagnosticScope{State: "empty"}, Answer: "failed"}
	diagnostic.ModelFailure = classifyDiagnosticModelFailure(context.DeadlineExceeded)
	if diagnostic.finding() != "model_timeout" {
		t.Fatal(diagnostic.finding())
	}
	diagnostic.ModelFailure = classifyDiagnosticModelFailure(errors.New("provider rejected request"))
	if diagnostic.finding() != "model_error" {
		t.Fatal(diagnostic.finding())
	}
}

func TestQuestionDiagnosticsAcrossTurns(t *testing.T) {
	db := setupChatListTestDB(t)
	if err := db.AutoMigrate(&entity.ChatSession{}, &entity.ConversationMessage{}); err != nil {
		t.Fatal(err)
	}
	ctx := permission.WithIdentity(t.Context(), "user-1", "user-1")
	store := dao.NewChatSessionDAO()
	chat := &entity.Chat{
		ID: "chat", TenantID: "user-1", LLMID: "test@provider", Status: strPtr(common.StatusDialogValid),
		LLMSetting: entity.JSONMap{}, PromptConfig: entity.JSONMap{}, KBIDs: entity.JSONSlice{},
	}
	if err := db.Create(chat).Error; err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"session", "other-session"} {
		session := &entity.ChatSession{ID: id, DialogID: chat.ID, UserID: strPtr("user-1")}
		if err := store.Create(ctx, db, session); err != nil {
			t.Fatal(err)
		}
	}
	pipeline := &fakePipeline{}
	svc := &ChatSessionService{
		chatSessionDAO: store, permissionChecker: permission.NewDatabaseChecker(db), pipeline: pipeline,
	}
	tests := []struct {
		id, answer, answerStatus, finding, search string
		stream                                    bool
		selected                                  int
	}{
		{id: "first", answer: "answer", answerStatus: "answered", finding: "answered", search: "completed", selected: 1},
		{id: "second", answer: "**ERROR**: backend down", answerStatus: "failed", finding: "search_failed", search: "failed", stream: true},
		{id: "third", answerStatus: "empty", finding: "no_answer_with_chunks", search: "completed", selected: 1},
	}
	original := []diagnosticChunk{{ID: "first-chunk", Content: "private source"}}
	prompt := []diagnosticChunk{}
	for _, test := range tests {
		pipeline.resultChan = makeResultChan(AsyncChatResult{
			Answer: test.answer, Final: true,
			diagnostic: &chatDiagnostic{
				Scope: chatDiagnosticScope{State: "unknown"}, Search: test.search,
				SearchChunks: test.selected, SelectedChunks: test.selected,
				evidence: &chatDiagnosticEvidence{SearchChunks: &original, PromptChunks: &prompt},
			},
		})
		msg := map[string]interface{}{"role": "user", "id": test.id, "content": "question"}
		_, err := svc.ChatCompletions(ctx, chat.ID, "session", []map[string]interface{}{msg}, "", nil, "", nil, nil, false, test.stream, make(chan string, 8))
		if err != nil {
			t.Fatal(err)
		}
	}
	duplicate := map[string]interface{}{"role": "user", "id": "first", "content": "duplicate"}
	if _, err := svc.ChatCompletions(ctx, chat.ID, "session", []map[string]interface{}{duplicate}, "", nil, "", nil, nil, false, false, nil); err == nil {
		t.Fatal("completion accepted a duplicate question ID in the session")
	}
	for _, test := range tests {
		result, _, err := svc.GetQuestionDiagnostic(ctx, chat.ID, "session", test.id)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			QuestionID string `json:"question_id"`
			Finding    string `json:"finding"`
			Answer     string `json:"answer"`
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if got.QuestionID != test.id || got.Finding != test.finding || got.Answer != test.answerStatus {
			t.Errorf("diagnostics for %q: %s", test.id, raw)
		}
	}
	adminResult, err := LoadQuestionDiagnostic(ctx, "session", "first")
	if err != nil || adminResult.Evidence == nil ||
		!reflect.DeepEqual(*adminResult.Evidence.SearchChunks, original) ||
		adminResult.Evidence.PromptChunks == nil || len(*adminResult.Evidence.PromptChunks) != 0 {
		t.Fatalf("saved evidence = %+v, err = %v", adminResult, err)
	}
	ownerResult, _, err := svc.GetQuestionDiagnostic(ctx, chat.ID, "session", "first")
	if err != nil || ownerResult.Evidence == nil ||
		!reflect.DeepEqual(*ownerResult.Evidence.SearchChunks, []diagnosticChunk{{Restricted: true}}) {
		t.Fatalf("unverifiable source exposed in session: %+v, err = %v", ownerResult, err)
	}
	if _, code, err := svc.GetQuestionDiagnostic(ctx, chat.ID, "other-session", "first"); err == nil || code != common.CodeNotFound {
		t.Fatalf("diagnostics resolved in wrong session: code=%v, err=%v", code, err)
	}
	other := permission.WithIdentity(t.Context(), "other-user", "user-1")
	if _, _, err := svc.GetQuestionDiagnostic(other, chat.ID, "session", "first"); err == nil {
		t.Fatal("another user read diagnostics")
	}
	payload, _, err := svc.GetSession(ctx, chat.ID, "session")
	if err != nil {
		t.Fatal(err)
	}
	for _, message := range payload.Messages {
		if _, ok := message["retrieval_diagnostic"]; ok {
			t.Fatal("session history exposed internal metadata")
		}
	}
	if err := db.Model(&entity.ChatSession{}).Where("id = ?", "session").Update("user_id", "other-user").Error; err != nil {
		t.Fatal(err)
	}
	if _, code, err := svc.GetQuestionDiagnostic(ctx, chat.ID, "session", "first"); err == nil || code != common.CodeNotFound {
		t.Fatalf("chat owner read another user's diagnostics: code=%v, err=%v", code, err)
	}
}

func TestQuestionDiagnosticScopeAndFinding(t *testing.T) {
	db := setupChatListTestDB(t)
	if err := db.AutoMigrate(&entity.Knowledgebase{}, &entity.Document{}, &entity.IngestionTask{}); err != nil {
		t.Fatal(err)
	}
	valid := strPtr(string(entity.StatusValid))
	datasets := []entity.Knowledgebase{
		{ID: "kb", UserID: "user-1", TenantID: "user-1", Status: valid},
		{ID: "empty", UserID: "user-1", TenantID: "user-1", Status: valid},
		{ID: "other", UserID: "user-2", TenantID: "user-2", Status: valid},
	}
	documents := []entity.Document{
		{ID: "indexed", KbID: "kb", UserID: "user-1", ChunkNum: 2, Status: valid, ParserConfig: entity.JSONMap{}},
		{ID: "queued", KbID: "kb", UserID: "user-1", ChunkNum: 1, Status: valid, ParserConfig: entity.JSONMap{}},
		{ID: "outside", KbID: "other", UserID: "user-2", ChunkNum: 4, Status: valid, ParserConfig: entity.JSONMap{}},
	}
	task := entity.IngestionTask{ID: "task", DocumentID: "queued", DatasetID: "kb", UserID: "user-1", Status: common.SCHEDULED}
	for _, row := range []interface{}{&datasets, &documents, &task} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	ctx := permission.WithIdentity(t.Context(), "user-1", "user-1")
	chunks := []diagnosticChunk{
		{DocumentID: "indexed", Content: "readable evidence"},
		{DocumentID: "outside", Content: "restricted evidence"},
	}
	diagnostic := &QuestionDiagnostic{
		chatDiagnostic: chatDiagnostic{Scope: chatDiagnosticScope{DatasetIDs: []string{"kb"}}},
		Evidence:       &chatDiagnosticEvidence{SearchChunks: &chunks},
	}
	if err := restrictDiagnosticEvidence(ctx, diagnostic); err != nil {
		t.Fatal(err)
	}
	if chunks[0].Content != "readable evidence" || chunks[1] != (diagnosticChunk{Restricted: true}) {
		t.Fatalf("document permissions not respected: %+v", chunks)
	}

	tests := []struct {
		kb, document, state, finding string
		readable                     []string
	}{
		{kb: "empty", state: "empty", finding: "no_document"},
		{kb: "kb", document: "outside", state: "missing", finding: "no_document"},
		{kb: "kb", document: "indexed", state: "indexed", finding: "no_matching_chunk", readable: []string{"indexed"}},
		{kb: "kb", document: "queued", state: "indexing", finding: "indexing_incomplete", readable: []string{"queued"}},
		{kb: "kb", state: "unknown", finding: "no_chunks_source_unknown"},
	}
	for _, test := range tests {
		var expected []string
		if test.document != "" {
			expected = []string{test.document}
		}
		scope := inspectChatDiagnosticScope(ctx, []string{test.kb}, expected)
		diagnostic := chatDiagnostic{Scope: scope, Search: "completed", Answer: "empty_response"}
		if scope.State != test.state || !reflect.DeepEqual(scope.ReadableExpectedDocumentIDs, test.readable) || diagnostic.finding() != test.finding {
			t.Errorf("dataset=%q document=%q: scope=%+v, finding=%q", test.kb, test.document, scope, diagnostic.finding())
		}
	}
}
