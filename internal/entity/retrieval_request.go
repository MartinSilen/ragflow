package entity

// RetrievalRequest records a search and the chunks returned by the retrieval API.
type RetrievalRequest struct {
	ID         string    `gorm:"primaryKey;size:32" json:"id"`
	UserID     string    `gorm:"size:32;not null" json:"user_id"`
	Question   string    `gorm:"type:longtext;not null" json:"question"`
	DatasetIDs JSONSlice `gorm:"type:longtext;not null" json:"dataset_ids"`
	ChunkCount int       `gorm:"not null" json:"chunk_count"`
	CreatedAt  int64     `gorm:"autoCreateTime:milli;index" json:"created_at"`
	Chunks     string    `gorm:"type:longtext;not null" json:"-"`
}

func (RetrievalRequest) TableName() string { return "retrieval_request" }
