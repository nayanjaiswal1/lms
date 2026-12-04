package interviewexp

import "time"

type Post struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"author_id"`
	Company   string    `json:"company"`
	Position  string    `json:"position"`
	Tags      []string  `json:"tags"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Entry struct {
	ID         string    `json:"id"`
	PostID     string    `json:"post_id"`
	AuthorID   string    `json:"author_id"`
	RoundLabel string    `json:"round_label"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Qna struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	EntryID   *string   `json:"entry_id,omitempty"`
	AuthorID  string    `json:"author_id"`
	Question  string    `json:"question"`
	Answer    *string   `json:"answer,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Score     int       `json:"score"`
	MyVote    int       `json:"my_vote"`
}

type Comment struct {
	ID        string    `json:"id"`
	QnaID     string    `json:"qna_id"`
	ParentID  *string   `json:"parent_id,omitempty"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	Deleted   bool      `json:"deleted"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Score     int       `json:"score"`
	MyVote    int       `json:"my_vote"`
	Replies   []Comment `json:"replies"`
}

type QnaWithComments struct {
	Qna
	Comments []Comment `json:"comments"`
}

type EntryWithQna struct {
	Entry
	Qna []QnaWithComments `json:"qna"`
}

type PostDetail struct {
	Post
	Entries       []EntryWithQna    `json:"entries"`
	StandaloneQna []QnaWithComments `json:"standalone_qna"`
}

type CreatePostRequest struct {
	Company  string   `json:"company"`
	Position string   `json:"position"`
	Tags     []string `json:"tags"`
	Title    string   `json:"title"`
}

type CreateEntryRequest struct {
	RoundLabel string `json:"round_label"`
	Content    string `json:"content"`
}

type CreateQnaRequest struct {
	Question string  `json:"question"`
	Answer   *string `json:"answer"`
}

type UpdateQnaRequest struct {
	Question *string `json:"question"`
	Answer   *string `json:"answer"`
}

type CreateCommentRequest struct {
	Content  string  `json:"content"`
	ParentID *string `json:"parent_id"`
}

type UpdateCommentRequest struct {
	Content string `json:"content"`
}

type VoteRequest struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Value      int    `json:"value"`
}

type ListFilter struct {
	Company  *string
	Position *string
	Tag      *string
	Query    *string

	Limit  int
	Offset int
}

const DefaultListLimit = 100
const MaxListLimit = 100

type FaqItem struct {
	QnaID     string    `json:"qna_id"`
	PostID    string    `json:"post_id"`
	Question  string    `json:"question"`
	Answer    *string   `json:"answer,omitempty"`
	Company   string    `json:"company"`
	Position  string    `json:"position"`
	Tags      []string  `json:"tags"`
	Score     int       `json:"score"`
	Status    string    `json:"status"`
	IsStarred bool      `json:"is_starred"`
	CreatedAt time.Time `json:"created_at"`
}

type FaqFilter struct {
	Company *string
	Tag     *string
	Status  *string
}

type UpdateFaqStatusRequest struct {
	Status string `json:"status"`
}

type UpdateFaqStarredRequest struct {
	Starred bool `json:"starred"`
}
