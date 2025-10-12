package blog

import "time"

const TimeFormat = time.RFC1123

type Comment struct {
    PostID    int
    Author    string
    Content   string
    CreatedAt time.Time
}

type Rating struct {
    PostID    int
    Score     int
    CreatedAt time.Time
}

type Post struct {
    ID        int
    Title     string
    Content   string
    Author    string
    CreatedAt time.Time
    Comments  []Comment
    Ratings   []Rating
}

type Blog struct {
    posts  []Post
    nextID int
}

func NewBlog(seed []Post) *Blog {
    posts := make([]Post, len(seed))
    copy(posts, seed)
    maxID := 0
    for i, p := range posts {
        if p.ID > maxID {
            maxID = p.ID
        }
        if p.CreatedAt.IsZero() {
            posts[i].CreatedAt = time.Now()
        }
        for j, c := range posts[i].Comments {
            if c.CreatedAt.IsZero() {
                posts[i].Comments[j].CreatedAt = time.Now()
            }
            if c.PostID != posts[i].ID {
                posts[i].Comments[j].PostID = posts[i].ID
            }
        }
        for j, r := range posts[i].Ratings {
            if r.CreatedAt.IsZero() {
                posts[i].Ratings[j].CreatedAt = time.Now()
            }
            if r.PostID != posts[i].ID {
                posts[i].Ratings[j].PostID = posts[i].ID
            }
            if posts[i].Ratings[j].Score < 1 {
                posts[i].Ratings[j].Score = 1
            }
            if posts[i].Ratings[j].Score > 5 {
                posts[i].Ratings[j].Score = 5
            }
        }
    }
    return &Blog{posts: posts, nextID: maxID + 1}
}

func (b *Blog) CreatePost(title, content, author string) Post {
    post := Post{ID: b.nextID, Title: title, Content: content, Author: author, CreatedAt: time.Now()}
    b.posts = append(b.posts, post)
    b.nextID++
    return post
}

func (b *Blog) ListPosts() []Post {
    return b.posts
}

func (b *Blog) GetPostByID(id int) (Post, bool) {
    for _, p := range b.posts {
        if p.ID == id {
            return p, true
        }
    }
    return Post{}, false
}

func (b *Blog) AddComment(postID int, author, content string) (Comment, bool) {
    for i, p := range b.posts {
        if p.ID == postID {
            comment := Comment{PostID: postID, Author: author, Content: content, CreatedAt: time.Now()}
            b.posts[i].Comments = append(b.posts[i].Comments, comment)
            return comment, true
        }
    }
    return Comment{}, false
}

func (b *Blog) ListComments(postID int) ([]Comment, bool) {
    for _, p := range b.posts {
        if p.ID == postID {
            return p.Comments, true
        }
    }
    return nil, false
}

func (b *Blog) AddRating(postID int, score int) (Rating, bool) {
    if score < 1 || score > 5 {
        return Rating{}, false
    }
    for i, p := range b.posts {
        if p.ID == postID {
            rating := Rating{PostID: postID, Score: score, CreatedAt: time.Now()}
            b.posts[i].Ratings = append(b.posts[i].Ratings, rating)
            return rating, true
        }
    }
    return Rating{}, false
}

func (b *Blog) ListRatings(postID int) ([]Rating, bool) {
    for _, p := range b.posts {
        if p.ID == postID {
            return p.Ratings, true
        }
    }
    return nil, false
}

func (b *Blog) RatingSummary(postID int) (float64, int, bool) {
    for _, p := range b.posts {
        if p.ID == postID {
            total := 0
            for _, r := range p.Ratings {
                total += r.Score
            }
            count := len(p.Ratings)
            if count == 0 {
                return 0, 0, true
            }
            avg := float64(total) / float64(count)
            return avg, count, true
        }
    }
    return 0, 0, false
}
