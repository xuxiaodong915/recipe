package models

import "time"

// Message represents a public message board post.
// If RecipeID is set, the message is about a specific recipe.
type Message struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"user_id" gorm:"size:100;not null;index"`
	UserName  string    `json:"user_name" gorm:"size:50"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	RecipeID  *uint     `json:"recipe_id" gorm:"index"`
	Recipe    *Recipe   `json:"recipe,omitempty" gorm:"foreignKey:RecipeID"`
	CreatedAt time.Time `json:"created_at"`
}

// MessageResponse is the API-friendly message struct
type MessageResponse struct {
	ID        uint        `json:"id"`
	UserID    string      `json:"user_id"`
	UserName  string      `json:"user_name"`
	Content   string      `json:"content"`
	RecipeID  *uint       `json:"recipe_id"`
	Recipe    *RecipeBrief `json:"recipe,omitempty"`
	CreatedAt string      `json:"created_at"`
}

// MessageListResponse wraps paginated message responses
type MessageListResponse struct {
	Messages []MessageResponse `json:"messages"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	Size     int               `json:"size"`
}

// ToResponse converts a Message to MessageResponse
func (m *Message) ToResponse() MessageResponse {
	resp := MessageResponse{
		ID:        m.ID,
		UserID:    m.UserID,
		UserName:  m.UserName,
		Content:   m.Content,
		RecipeID:  m.RecipeID,
		CreatedAt: m.CreatedAt.Format("2006-01-02 15:04"),
	}
	if m.Recipe != nil {
		rb := m.Recipe.ToBrief()
		resp.Recipe = &rb
	}
	return resp
}
