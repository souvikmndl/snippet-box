package mocks

import (
	"time"

	"github.com/souviks72/snippetbox/internal/models"
)

var mockSnippet = models.Snippet{
	ID:      1,
	Title:   "An old silent pond",
	Content: "An old silent pond...",
	Created: time.Now(),
	Expires: time.Now(),
}

// SnippetModel is a mock
type SnippetModel struct{}

// Insert mocks the Insert from Snippet db
func (m *SnippetModel) Insert(title, content string, expires int) (int, error) {
	return 2, nil
}

// Get mocks the Get func from Snippet db
func (m *SnippetModel) Get(id int) (models.Snippet, error) {
	switch id {
	case 1:
		return mockSnippet, nil
	default:
		return models.Snippet{}, models.ErrNoRecord
	}
}

// Latest mocks the Latest() func from Snippet db
func (m *SnippetModel) Latest() ([]models.Snippet, error) {
	return []models.Snippet{mockSnippet}, nil
}
