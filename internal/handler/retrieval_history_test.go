package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/ingestion/testutil"
	"ragflow/internal/service"
)

func TestRetrievalHistoryStoresReturnedChunksInResponseOrder(t *testing.T) {
	db := testutil.SetupTestDB(t, &entity.RetrievalRequest{})
	t.Cleanup(testutil.ReplaceDBForTest(t, db))
	fake := &fakeSearchDatasetsService{}
	handler := &DatasetsHandler{searchDatasetsService: fake}
	router := gin.New()
	router.POST("/api/v1/retrieval", func(c *gin.Context) {
		c.Set("user", &entity.User{ID: "external-user"})
		handler.SearchDatasets(c)
	})

	var previousID string
	for _, chunks := range [][]map[string]interface{}{
		{
			{"id": "chunk-2", "document_id": "doc-2", "content": "First <fragment>", "similarity": 0.9},
			{"id": "chunk-1", "document_id": "doc-1", "content": "Second fragment", "similarity": 0.8},
		},
		{},
	} {
		fake.resp = &service.SearchDatasetsResponse{Chunks: chunks, Total: int64(len(chunks))}
		request := httptest.NewRequest(http.MethodPost, "/api/v1/retrieval", strings.NewReader(`{"question":"some question","dataset_ids":["kb-1"]}`))
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)

		var body struct {
			Code common.ErrorCode
			Data struct{ Chunks json.RawMessage }
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Code != common.CodeSuccess {
			t.Fatalf("retrieval response = %s, err = %v", recorder.Body.String(), err)
		}
		requestID := recorder.Header().Get("X-Retrieval-Request-ID")
		if requestID == "" || requestID == previousID {
			t.Fatalf("missing or repeated request ID %q", requestID)
		}
		previousID = requestID
		var row entity.RetrievalRequest
		if err := dao.DB.Take(&row, "id = ?", requestID).Error; err != nil {
			t.Fatal(err)
		}
		if row.UserID != "external-user" || row.Question != "some question" || row.ChunkCount != len(chunks) ||
			len(row.DatasetIDs) != 1 || row.DatasetIDs[0] != "kb-1" || !bytes.Equal([]byte(row.Chunks), body.Data.Chunks) || row.CreatedAt == 0 {
			t.Fatalf("stored row = %+v, API chunks = %s", row, body.Data.Chunks)
		}
	}
}
