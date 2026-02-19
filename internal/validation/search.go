package validation

// AddResponseRequest defines the validation schema for adding a search response
// @Description Search response creation request
type AddResponseRequest struct {
	Question          string `json:"question" binding:"required" example:"How do I create a goroutine?" swaggertype:"string" description:"The search query or question (required)"`
	SearchID          string `json:"searchId" example:"1" swaggertype:"string" description:"ID of an existing search (required for related questions)"`
	IsRelatedQuestion *bool  `json:"isRelatedQuestion" example:"false" swaggertype:"boolean" description:"Whether this is a follow-up question to an existing search"`
}
