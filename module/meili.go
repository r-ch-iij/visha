package module

import (
	"errors"
	"log"
	"sync"
	"time"

	"github.com/meilisearch/meilisearch-go"
)

const (
	KnowledgeIndex = "knowledge"
	CommentsIndex  = "ticket-comments"
)

type SearchDoc struct {
	ID    uint     `json:"id"`
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
}

// CommentDoc is the search document for a ticket comment (対応ログ).
type CommentDoc struct {
	ID          uint   `json:"id"`
	TicketID    uint   `json:"ticketId"`
	TicketTitle string `json:"ticketTitle"`
	Body        string `json:"body"`
	AuthorName  string `json:"authorName"`
	CreatedAt   int64  `json:"createdAt"`
}

type MeiliModule struct {
	client   meilisearch.ServiceManager
	host     string
	apiKey   string
	mu       sync.RWMutex
	enabled  bool
	retrying bool
}

func NewMeiliModule(host, apiKey string) *MeiliModule {
	m := &MeiliModule{host: host, apiKey: apiKey}
	if host != "" {
		m.client = meilisearch.New(host, meilisearch.WithAPIKey(apiKey))
		if err := m.init(); err != nil {
			log.Printf("[WARN] meilisearch: not ready yet (%v). retrying in background...", err)
			m.ensureConnected()
		}
	} else {
		log.Println("[WARN] Meilisearch is not configured")
	}
	return m
}

func (m *MeiliModule) init() error {
	if m.client == nil {
		return errors.New("meilisearch not configured")
	}
	index := m.client.Index(KnowledgeIndex)
	if _, err := index.UpdateSearchableAttributes(&[]string{"title", "tags", "body"}); err != nil {
		return err
	}
	if _, err := index.UpdateFilterableAttributes(&[]interface{}{"tags"}); err != nil {
		return err
	}
	ci := m.client.Index(CommentsIndex)
	if _, err := ci.UpdateSearchableAttributes(&[]string{"ticketTitle", "body", "authorName"}); err != nil {
		return err
	}
	if _, err := ci.UpdateFilterableAttributes(&[]interface{}{"ticketId"}); err != nil {
		return err
	}
	m.setEnabled(true)
	log.Println("[INFO] Meilisearch connected:", m.host)
	return nil
}

// ensureConnected starts a background goroutine that retries the connection
// until Meilisearch becomes reachable.
func (m *MeiliModule) ensureConnected() {
	if m.Enabled() {
		return
	}
	m.mu.Lock()
	if m.retrying {
		m.mu.Unlock()
		return
	}
	m.retrying = true
	m.mu.Unlock()
	go func() {
		defer func() {
			m.mu.Lock()
			m.retrying = false
			m.mu.Unlock()
		}()
		for {
			if err := m.init(); err == nil {
				log.Println("[INFO] Meilisearch connection established")
				return
			}
			time.Sleep(15 * time.Second)
		}
	}()
}

func (m *MeiliModule) Enabled() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.enabled
}

func (m *MeiliModule) setEnabled(v bool) {
	m.mu.Lock()
	m.enabled = v
	m.mu.Unlock()
}

func (m *MeiliModule) IndexArticle(id uint, title, body string, tags []string) error {
	if !m.Enabled() {
		return nil
	}
	doc := SearchDoc{ID: id, Title: title, Body: body, Tags: tags}
	_, err := m.client.Index(KnowledgeIndex).AddDocuments(doc, nil)
	if err != nil {
		m.setEnabled(false)
		m.ensureConnected()
		return err
	}
	return nil
}

func (m *MeiliModule) DeleteArticle(id uint) error {
	if !m.Enabled() {
		return nil
	}
	_, err := m.client.Index(KnowledgeIndex).DeleteDocument(u64toa(id), nil)
	if err != nil {
		m.setEnabled(false)
		m.ensureConnected()
		return err
	}
	return nil
}

// IndexComment indexes a ticket comment (対応ログ).
func (m *MeiliModule) IndexComment(doc CommentDoc) error {
	if !m.Enabled() {
		return nil
	}
	_, err := m.client.Index(CommentsIndex).AddDocuments(doc, nil)
	if err != nil {
		m.setEnabled(false)
		m.ensureConnected()
		return err
	}
	return nil
}

func (m *MeiliModule) DeleteCommentDoc(id uint) error {
	if !m.Enabled() {
		return nil
	}
	_, err := m.client.Index(CommentsIndex).DeleteDocument(u64toa(id), nil)
	if err != nil {
		m.setEnabled(false)
		m.ensureConnected()
		return err
	}
	return nil
}

// DeleteCommentsByTicket removes all comment docs of a ticket.
func (m *MeiliModule) DeleteCommentsByTicket(ticketID uint) error {
	if !m.Enabled() {
		return nil
	}
	_, err := m.client.Index(CommentsIndex).DeleteDocumentsByFilter(
		map[string]interface{}{"ticketId": ticketID}, nil)
	if err != nil {
		m.setEnabled(false)
		m.ensureConnected()
		return err
	}
	return nil
}

type commentHit struct {
	ID          uint   `json:"id"`
	TicketID    uint   `json:"ticketId"`
	TicketTitle string `json:"ticketTitle"`
	Body        string `json:"body"`
	AuthorName  string `json:"authorName"`
	CreatedAt   int64  `json:"createdAt"`
	Formatted   struct {
		TicketTitle string `json:"ticketTitle"`
		Body        string `json:"body"`
	} `json:"_formatted"`
}

type CommentSearchHit struct {
	ID                   uint   `json:"id"`
	TicketID             uint   `json:"ticketId"`
	TicketTitle          string `json:"ticketTitle"`
	Body                 string `json:"body"`
	AuthorName           string `json:"authorName"`
	CreatedAt            int64  `json:"createdAt"`
	FormattedTicketTitle string `json:"formattedTicketTitle"`
	FormattedBody        string `json:"formattedBody"`
}

// SearchComments fuzzy-searches ticket comments.
func (m *MeiliModule) SearchComments(query string, limit int) ([]CommentSearchHit, error) {
	if !m.Enabled() {
		return nil, nil
	}
	if limit < 1 {
		limit = 20
	}
	req := &meilisearch.SearchRequest{
		Limit:                 int64(limit),
		AttributesToHighlight: []string{"ticketTitle", "body"},
		HighlightPreTag:       "<mark>",
		HighlightPostTag:      "</mark>",
	}
	resp, err := m.client.Index(CommentsIndex).Search(query, req)
	if err != nil {
		return nil, err
	}
	out := make([]CommentSearchHit, 0, len(resp.Hits))
	for _, hit := range resp.Hits {
		var h commentHit
		if err := hit.DecodeInto(&h); err != nil {
			return nil, err
		}
		ct := h.Formatted.TicketTitle
		if ct == "" {
			ct = h.TicketTitle
		}
		cb := h.Formatted.Body
		if cb == "" {
			cb = h.Body
		}
		out = append(out, CommentSearchHit{
			ID:                   h.ID,
			TicketID:             h.TicketID,
			TicketTitle:          h.TicketTitle,
			Body:                 h.Body,
			AuthorName:           h.AuthorName,
			CreatedAt:            h.CreatedAt,
			FormattedTicketTitle: ct,
			FormattedBody:        cb,
		})
	}
	return out, nil
}

type meiliHit struct {
	ID    uint     `json:"id"`
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
	Formatted struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	} `json:"_formatted"`
}

type SearchHit struct {
	ID             uint     `json:"id"`
	Title          string   `json:"title"`
	Body           string   `json:"body"`
	Tags           []string `json:"tags"`
	FormattedTitle string   `json:"formattedTitle"`
	FormattedBody  string   `json:"formattedBody"`
}

type SearchResult struct {
	Hits []SearchHit `json:"hits"`
}

func (m *MeiliModule) Search(query string, limit int) (*SearchResult, error) {
	if !m.Enabled() {
		return nil, nil
	}
	req := &meilisearch.SearchRequest{
		Limit:                int64(limit),
		AttributesToHighlight: []string{"title", "body"},
		HighlightPreTag:      "<mark>",
		HighlightPostTag:     "</mark>",
	}
	resp, err := m.client.Index(KnowledgeIndex).Search(query, req)
	if err != nil {
		return nil, err
	}
	out := &SearchResult{Hits: []SearchHit{}}
	for _, hit := range resp.Hits {
		var h meiliHit
		if err := hit.DecodeInto(&h); err != nil {
			return nil, err
		}
		article := SearchHit{
			ID:             h.ID,
			Title:          h.Title,
			Body:           h.Body,
			Tags:           h.Tags,
			FormattedTitle: h.Formatted.Title,
			FormattedBody:  h.Formatted.Body,
		}
		if article.FormattedTitle == "" {
			article.FormattedTitle = article.Title
		}
		if article.FormattedBody == "" {
			article.FormattedBody = article.Body
		}
		out.Hits = append(out.Hits, article)
	}
	return out, nil
}
