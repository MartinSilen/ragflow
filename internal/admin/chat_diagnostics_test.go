package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/server"
)

func TestListChatDiagnosticsFiltersAndPaginates(t *testing.T) {
	handler := setupAdminUserDetailTest(t)
	db := dao.DB
	if err := db.AutoMigrate(&entity.Chat{}, &entity.ChatSession{}, &entity.ConversationMessage{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, id := range []string{"user-1", "user-2"} {
		chat := entity.Chat{ID: "chat-" + id, UserID: id, TenantID: id, LLMID: "model", LLMSetting: entity.JSONMap{}, PromptConfig: entity.JSONMap{}, KBIDs: entity.JSONSlice{}, Status: strptr(string(entity.StatusValid))}
		if err := db.Create(&chat).Error; err != nil {
			t.Fatal(err)
		}
		session := entity.ChatSession{ID: "session-" + id, DialogID: chat.ID, UserID: strptr(id)}
		if err := db.Create(&session).Error; err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			questionID := fmt.Sprintf("%s-q%d", id, i)
			question := "question " + questionID
			diagnostic := `{"search":"completed","search_chunks":1,"answer":"answered","scope":{"state":"unknown"}}`
			if err := db.Create(&entity.ConversationMessage{
				ConversationID: session.ID, Position: i,
				ConversationMessageFields: entity.ConversationMessageFields{
					MessageID: &questionID, Role: strptr("user"), Content: &question,
					Metadata:  fmt.Sprintf(`{"retrieval_diagnostic":%s}`, diagnostic),
					CreatedAt: ptrFloat(float64(now.Unix())),
				},
			}).Error; err != nil {
				t.Fatal(err)
			}
		}
		if err := db.Create(&entity.ConversationMessage{
			ConversationID: session.ID, Position: 2,
			ConversationMessageFields: entity.ConversationMessageFields{
				MessageID: strptr("without-diagnostic"), Role: strptr("user"),
				Metadata: `{"other":"retrieval_diagnostic"}`,
			},
		}).Error; err != nil {
			t.Fatal(err)
		}
	}
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/chat-diagnostics?user_id=user-1&page=2&page_size=1", nil)
	handler.ListChatDiagnostics(ctx)
	var response adminTestResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	var rows []dao.QuestionDiagnosticRow
	if err := json.Unmarshal(response.Data, &rows); err != nil {
		t.Fatal(err)
	}
	if response.Code != int(common.CodeSuccess) || response.Total == nil || *response.Total != 2 || len(rows) != 1 || rows[0].UserID != "user-1" {
		t.Fatalf("response=%s", recorder.Body.String())
	}
	var diagnostic map[string]interface{}
	if err := json.Unmarshal(rows[0].Diagnostic, &diagnostic); err != nil {
		t.Fatal(err)
	}
	if diagnostic["finding"] != "answered" || diagnostic["question_id"] != rows[0].QuestionID {
		t.Fatalf("diagnostic=%v", diagnostic)
	}
}

func TestListChatDiagnosticsUsesAdminProtectedRoute(t *testing.T) {
	t.Cleanup(func() {
		if err := server.Init(""); err != nil {
			t.Error(err)
		}
	})
	const secret = "test-chat-diagnostics-secret"
	t.Setenv(common.EnvRAGFlowSecretKey, secret)
	if err := server.Init(""); err != nil {
		t.Fatal(err)
	}
	handler := setupAdminUserDetailTest(t)
	if err := dao.DB.AutoMigrate(&entity.ChatSession{}, &entity.ConversationMessage{}, &entity.RetrievalRequest{}); err != nil {
		t.Fatal(err)
	}
	chunks := `[{"id":"chunk-2","content":"First fragment"},{"id":"chunk-1","content":"Second fragment"}]`
	if err := dao.DB.Create(&entity.RetrievalRequest{
		ID: "request-1", UserID: "external-user", Question: "some question",
		DatasetIDs: entity.JSONSlice{"dataset"}, ChunkCount: 2, Chunks: chunks,
	}).Error; err != nil {
		t.Fatal(err)
	}
	accessToken := common.GenerateToken()
	if err := dao.DB.Model(&entity.User{}).Where("id = ?", "user-1").Update("access_token", accessToken).Error; err != nil {
		t.Fatal(err)
	}
	token, err := common.DumpAccessToken(accessToken, "", secret)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	NewRouter(handler).Setup(router)
	for _, test := range []struct {
		name, token string
		code        common.ErrorCode
	}{
		{name: "anonymous", code: common.CodeUnauthorized},
		{name: "ordinary user", token: token, code: common.CodeForbidden},
		{name: "superuser", token: token, code: common.CodeSuccess},
	} {
		if test.name == "superuser" {
			if err := dao.DB.Model(&entity.User{}).Where("id = ?", "user-1").Update("is_superuser", true).Error; err != nil {
				t.Fatal(err)
			}
		}
		for _, path := range []string{
			"/api/v1/admin/chat-diagnostics",
			"/api/v1/admin/chat-diagnostics/missing/missing",
			"/api/v1/admin/retrieval-requests?id=request-1",
			"/api/v1/admin/retrieval-requests/request-1",
		} {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Header.Set("Authorization", test.token)
			router.ServeHTTP(recorder, request)
			var response adminTestResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			expected := test.code
			if expected == common.CodeSuccess && path == "/api/v1/admin/chat-diagnostics/missing/missing" {
				expected = common.CodeNotFound
			}
			if response.Code != int(expected) {
				t.Fatalf("%s %s: status=%d body=%s", test.name, path, recorder.Code, recorder.Body.String())
			}
			if test.code != common.CodeSuccess {
				continue
			}
			switch path {
			case "/api/v1/admin/retrieval-requests?id=request-1":
				var rows []map[string]interface{}
				if err := json.Unmarshal(response.Data, &rows); err != nil || response.Total == nil || *response.Total != 1 ||
					len(rows) != 1 || rows[0]["id"] != "request-1" || rows[0]["chunks"] != nil {
					t.Fatalf("retrieval list = %s, err = %v", recorder.Body.String(), err)
				}
			case "/api/v1/admin/retrieval-requests/request-1":
				var detail struct{ Chunks json.RawMessage }
				if err := json.Unmarshal(response.Data, &detail); err != nil || string(detail.Chunks) != chunks {
					t.Fatalf("retrieval detail = %s, err = %v", recorder.Body.String(), err)
				}
			}
		}
	}
}

func strptr(value string) *string     { return &value }
func ptrFloat(value float64) *float64 { return &value }
