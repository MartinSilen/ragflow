//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

package service

import (
	"context"
	"sort"
	"strings"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
	"ragflow/internal/permission"
	"ragflow/internal/service/nlp"
)

// A message's document selection takes precedence over the request-wide filter.
func chatCompletionDocumentIDs(kwargs, lastMessage map[string]interface{}) []string {
	var ids []string
	raw, specified := lastMessage["doc_ids"]
	if !specified {
		value, _ := kwargs["doc_ids"].(string)
		for _, part := range strings.Split(value, ",") {
			if id := strings.TrimSpace(part); id != "" {
				ids = append(ids, id)
			}
		}
		return ids
	}
	switch values := raw.(type) {
	case []string:
		for _, id := range values {
			if id != "" {
				ids = append(ids, id)
			}
		}
	case []interface{}:
		for _, value := range values {
			if id, ok := value.(string); ok && id != "" {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

type chatDiagnosticScope struct {
	DatasetIDs                  []string `json:"dataset_ids"`
	ExpectedDocumentIDs         []string `json:"expected_document_ids"`
	ReadableExpectedDocumentIDs []string `json:"readable_expected_document_ids,omitempty"`
	State                       string   `json:"state"`
	EmptyReason                 string   `json:"empty_reason,omitempty"`
}

type chatDiagnosticDocument struct {
	ID       string  `gorm:"column:id"`
	ChunkNum int64   `gorm:"column:chunk_num"`
	Task     *string `gorm:"column:task_status"`
}

func inspectChatDiagnosticScope(ctx context.Context, kbIDs, expectedDocIDs []string) chatDiagnosticScope {
	documentIDs, products := nlp.SplitRetrievalDocIDs(kbIDs, expectedDocIDs)
	scope := chatDiagnosticScope{
		DatasetIDs:          uniqueNonEmptyStrings(kbIDs),
		ExpectedDocumentIDs: uniqueNonEmptyStrings(documentIDs),
		State:               "unknown",
	}
	if len(scope.DatasetIDs) == 0 {
		scope.State = "empty"
		scope.EmptyReason = "no_datasets"
		return scope
	}
	if dao.DB == nil {
		return scope
	}

	latestTask := `SELECT ingestion_task.status FROM ingestion_task
		WHERE ingestion_task.document_id = document.id
		ORDER BY COALESCE(ingestion_task.create_time, 0) DESC, ingestion_task.id DESC LIMIT 1`
	var documents []chatDiagnosticDocument
	checker := permission.NewDatabaseChecker(dao.DB)
	for _, datasetID := range scope.DatasetIDs {
		readable, err := checker.QueryScope(ctx, permission.ScopeQuery{
			Kind:      permission.ResourceKindDocument,
			Parent:    permission.ResourceRef{Kind: permission.ResourceKindDataset, ID: datasetID},
			Operation: permission.OperationRead,
		})
		if err != nil {
			return scope
		}
		query := readable.Apply(dao.DB.WithContext(ctx).Table("document").
			Where("document.kb_id = ? AND document.status = ?", datasetID, string(entity.StatusValid)))
		if len(scope.ExpectedDocumentIDs) == 0 {
			var ids []string
			if err := query.Limit(1).Pluck("document.id", &ids).Error; err != nil || len(ids) > 0 {
				return scope
			}
			continue
		}
		var rows []chatDiagnosticDocument
		if err := query.Select("document.id, document.chunk_num, (?) AS task_status", dao.DB.Raw(latestTask)).
			Where("document.id IN ?", scope.ExpectedDocumentIDs).Find(&rows).Error; err != nil {
			return scope
		}
		documents = append(documents, rows...)
	}
	if len(scope.ExpectedDocumentIDs) == 0 {
		if len(expectedDocIDs) == 0 || len(products) == 0 {
			scope.State = "empty"
			scope.EmptyReason = "no_readable_documents"
		}
		return scope
	}
	indexed, indexing := 0, 0
	for _, document := range documents {
		scope.ReadableExpectedDocumentIDs = append(scope.ReadableExpectedDocumentIDs, document.ID)
		if document.Task != nil && isActiveDiagnosticIngestionStatus(*document.Task) {
			indexing++
		} else if document.ChunkNum > 0 || (document.Task != nil && *document.Task == common.COMPLETED) {
			indexed++
		}
	}
	sort.Strings(scope.ReadableExpectedDocumentIDs)
	if len(documents) == 0 {
		scope.State = "missing"
		return scope
	}
	if indexed == len(scope.ExpectedDocumentIDs) {
		scope.State = "indexed"
		return scope
	}
	if indexing == len(scope.ExpectedDocumentIDs) {
		scope.State = "indexing"
		return scope
	}
	if len(documents) == len(scope.ExpectedDocumentIDs) && indexed == 0 && indexing == 0 {
		scope.State = "unindexed"
		return scope
	}
	if indexed > 0 || indexing > 0 {
		scope.State = "mixed"
	}
	return scope
}

func isActiveDiagnosticIngestionStatus(status string) bool {
	switch status {
	case common.CREATED, common.SCHEDULED, common.RUNNING, common.STOPPING:
		return true
	default:
		return false
	}
}

func uniqueNonEmptyStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	unique := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	sort.Strings(unique)
	return unique
}
