package handler

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/service"
)

func saveRetrievalResponse(c *gin.Context, userID string, request *service.SearchDatasetsRequest, response *service.SearchDatasetsResponse) {
	if dao.DB == nil || response == nil {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	chunks, err := json.Marshal(response.Chunks)
	if err != nil {
		common.WarnCtx(ctx, "Could not encode retrieval results for diagnostics", zap.Error(err))
		return
	}
	datasetIDs := make(entity.JSONSlice, 0, len(request.DatasetIDs))
	for _, id := range request.DatasetIDs {
		datasetIDs = append(datasetIDs, id)
	}
	row := entity.RetrievalRequest{
		ID: common.GenerateToken(), UserID: userID, Question: request.Question, DatasetIDs: datasetIDs,
		ChunkCount: len(response.Chunks), Chunks: string(chunks),
	}
	db := dao.DB.WithContext(ctx).Session(&gorm.Session{Logger: dao.DB.Logger.LogMode(gormlogger.Silent)})
	if err := db.Create(&row).Error; err != nil {
		common.WarnCtx(ctx, "Could not save retrieval results for diagnostics", zap.String("retrieval_request_id", row.ID))
		return
	}
	c.Header("X-Retrieval-Request-ID", row.ID)
}
