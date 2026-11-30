package taskmodels

import "errors"

var ErrCommentOutcomeUnknown = errors.New("ClickUp comment creation outcome unknown")

type CommentCursor struct {
	Date string
	ID   string
}

type Comment struct {
	ID   string  `json:"id"`
	Date string  `json:"date"`
	Text *string `json:"comment_text"`
	User struct {
		ID       int    `json:"id"`
		Username string `json:"username"`
	} `json:"user"`
	ReplyCount *int              `json:"reply_count"`
	Fragments  []CommentFragment `json:"comment"`
}

type CommentFragment struct {
	Attributes struct {
		Link string `json:"link"`
	} `json:"attributes"`
	Type string `json:"type"`
	User struct {
		ID int `json:"id"`
	} `json:"user"`
}
