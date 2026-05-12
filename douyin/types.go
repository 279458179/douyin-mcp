package douyin

import "time"

// Aweme represents a Douyin video/post
type Aweme struct {
	AwemeID       string     `json:"aweme_id"`
	Desc          string     `json:"desc"`
	CreateTime    int64      `json:"create_time"`
	Author        Author     `json:"author"`
	Video         Video      `json:"video"`
	Statistics    Statistics `json:"statistics"`
	ShareURL      string     `json:"share_url"`
}

// Author represents a Douyin user
type Author struct {
	UID           string `json:"uid"`
	NickName      string `json:"nickname"`
	AvatarThumb   string `json:"avatar_thumb"`
	Signature     string `json:"signature"`
	FollowerCount int64  `json:"follower_count"`
}

// Statistics represents engagement metrics
type Statistics struct {
	DiggCount     int64 `json:"digg_count"`  // Likes
	CommentCount  int64 `json:"comment_count"`
	ShareCount    int64 `json:"share_count"`
	PlayCount     int64 `json:"play_count"`
	CollectCount  int64 `json:"collect_count"`
}

// Video represents video metadata
type Video struct {
	PlayAddr    PlayAddr `json:"play_addr"`
	Cover       Cover    `json:"cover"`
	Duration    int64    `json:"duration"`
	Width       int      `json:"width"`
	Height      int      `json:"height"`
}

// PlayAddr represents video play URL
type PlayAddr struct {
	URLList []string `json:"url_list"`
	URI     string   `json:"uri"`
}

// Cover represents video cover image
type Cover struct {
	URLList []string `json:"url_list"`
	URI     string   `json:"uri"`
}

// Comment represents a Douyin comment
type Comment struct {
	CommentID       string    `json:"cid"`
	Text            string    `json:"text"`
	CreateTime      int64     `json:"create_time"`
	User            Author    `json:"user"`
	DiggCount       int64     `json:"digg_count"`
	ReplyCommentID  string    `json:"reply_comment_id"`
	ReplyCount      int64     `json:"reply_comment_total"`
}

// FeedResponse represents API response for feeds
type FeedResponse struct {
	AwemeList []Aweme `json:"aweme_list"`
	HasMore   bool    `json:"has_more"`
	Cursor    int     `json:"cursor"`
}

// SearchResult represents search response
type SearchResult struct {
	Data    []Aweme `json:"data"`
	HasMore bool    `json:"has_more"`
	Cursor  int     `json:"cursor"`
}

// UserProfile represents user profile data
type UserProfile struct {
	User         Author      `json:"user"`
	AwemeList    []Aweme     `json:"aweme_list"`
	FollowerList []Author    `json:"follower_list"`
	FollowingList []Author   `json:"following_list"`
}

// PublishRequest represents video publish parameters
type PublishRequest struct {
	VideoPath    string   `json:"video_path"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Tags         []string `json:"tags"`
	ScheduleAt   string   `json:"schedule_at"`
	Visibility   string   `json:"visibility"`
	Location     string   `json:"location"`
	AllowComment bool     `json:"allow_comment"`
	AllowDuet    bool     `json:"allow_duet"`
}

// PublishResult represents publish response
type PublishResult struct {
	Success   bool      `json:"success"`
	AwemeID   string    `json:"aweme_id"`
	Message   string    `json:"message"`
	PublishAt time.Time `json:"publish_at"`
}

// LoginState represents current login state
type LoginState struct {
	LoggedIn bool   `json:"logged_in"`
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	Message  string `json:"message"`
}

// SearchFilter represents search filter options
type SearchFilter struct {
	Keyword     string `json:"keyword"`
	SortBy      string `json:"sort_by"`      // time, hot
	ContentType string `json:"content_type"` // video, image
	PublishTime string `json:"publish_time"` // day, week, month
	Cursor      int    `json:"cursor"`
	Limit       int    `json:"limit"`
}