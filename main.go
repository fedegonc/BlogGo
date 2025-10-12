package main

import (
	"bloggo/blog"
	"bloggo/cli"
)

func main() {
	var seed []blog.Post
	blogInstance := blog.NewBlog(seed)
	cli.Run(blogInstance)
}
