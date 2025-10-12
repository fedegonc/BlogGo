package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"bloggo/blog"
)

func Run(blogInstance *blog.Blog) {
	reader := bufio.NewReader(os.Stdin)
	for {
		printMenu()
		choice := prompt(reader, "Selecciona una opción")
		if !handleChoice(choice, reader, blogInstance) {
			return
		}
	}
}

func listPosts(b *blog.Blog) {
	posts := b.ListPosts()
	if len(posts) == 0 {
		fmt.Println("No hay posts aún")
		return
	}
	for _, p := range posts {
		printPostSummary(p)
	}
}

func createPost(reader *bufio.Reader, b *blog.Blog) {
	title, content, author := readPostFields(reader)
	if !validatePostFields(title, content, author) {
		fmt.Println("Todos los campos son obligatorios")
		return
	}
	post := b.CreatePost(title, content, author)
	fmt.Printf("Post creado con ID %d\n", post.ID)
}

func showPost(reader *bufio.Reader, b *blog.Blog) {
	idInput := prompt(reader, "ID del post")
	id, err := strconv.Atoi(idInput)
	if err != nil {
		fmt.Println("ID inválido")
		return
	}
	post, found := b.GetPostByID(id)
	if !found {
		fmt.Println("Post no encontrado")
		return
	}
	printPostDetail(post)
}

func prompt(reader *bufio.Reader, label string) string {
	fmt.Printf("%s: ", label)
	value, _ := reader.ReadString('\n')
	return strings.TrimSpace(value)
}

func printMenu() {
	fmt.Println()
	fmt.Println("Blog en memoria")
	fmt.Println("1) Listar posts")
	fmt.Println("2) Crear post")
	fmt.Println("3) Ver post por ID")
	fmt.Println("4) Comentar post")
	fmt.Println("5) Puntuar post")
	fmt.Println("6) Salir")
}

func handleChoice(choice string, reader *bufio.Reader, blogInstance *blog.Blog) bool {
	switch choice {
	case "1":
		listPosts(blogInstance)
	case "2":
		createPost(reader, blogInstance)
	case "3":
		showPost(reader, blogInstance)
	case "4":
		addComment(reader, blogInstance)
	case "5":
		fmt.Println("Hasta luego")
		return false
	default:
		fmt.Println("Opción inválida")
	}
	return true
}

func addComment(reader *bufio.Reader, b *blog.Blog) {
	idInput := prompt(reader, "ID del post a comentar")
	id, err := strconv.Atoi(idInput)
	if err != nil {
		fmt.Println("ID inválido")
		return
	}
	author, content := readCommentFields(reader)
	if !validateCommentFields(author, content) {
		fmt.Println("Autor y contenido del comentario son obligatorios")
		return
	}
	comment, ok := b.AddComment(id, author, content)
	if !ok {
		fmt.Println("Post no encontrado")
		return
	}
	fmt.Printf("Comentario agregado en %s\n", comment.CreatedAt.Format(blog.TimeFormat))
}

func ratePost(reader *bufio.Reader, b *blog.Blog) {
	idInput := prompt(reader, "ID del post a puntuar")
	id, err := strconv.Atoi(idInput)
	if err != nil {
		fmt.Println("ID inválido")
		return
	}
	scoreInput := prompt(reader, "Puntaje (1-5)")
	score, err := strconv.Atoi(scoreInput)
	if err != nil {
		fmt.Println("Puntaje inválido")
		return
	}
	rating, ok := b.AddRating(id, score)
	if !ok {
		fmt.Println("Post no encontrado o puntaje fuera de rango")
		return
	}
	avg, count, _ := b.RatingSummary(id)
	fmt.Printf("Puntaje registrado en %s\n", rating.CreatedAt.Format(blog.TimeFormat))
	fmt.Printf("Promedio actual: %.1f (%d votos)\n", avg, count)
}

func readPostFields(reader *bufio.Reader) (string, string, string) {
	title := prompt(reader, "Título")
	content := prompt(reader, "Contenido")
	author := prompt(reader, "Autor")
	return title, content, author
}

func validatePostFields(title, content, author string) bool {
	return title != "" && content != "" && author != ""
}

func readCommentFields(reader *bufio.Reader) (string, string) {
	author := prompt(reader, "Autor del comentario")
	content := prompt(reader, "Contenido del comentario")
	return author, content
}

func validateCommentFields(author, content string) bool {
	return author != "" && content != ""
}

func printPostSummary(p blog.Post) {
	avg, count := summarizeRatings(p.Ratings)
	if count == 0 {
		fmt.Printf("[%d] %s - %s (%s) | Sin puntajes\n", p.ID, p.Title, p.Author, p.CreatedAt.Format(blog.TimeFormat))
		return
	}
	fmt.Printf("[%d] %s - %s (%s) | ⭐ %.1f (%d votos)\n", p.ID, p.Title, p.Author, p.CreatedAt.Format(blog.TimeFormat), avg, count)
}

func printPostDetail(p blog.Post) {
	fmt.Println()
	fmt.Printf("[%d] %s\n", p.ID, p.Title)
	fmt.Printf("Autor: %s\n", p.Author)
	fmt.Printf("Fecha: %s\n", p.CreatedAt.Format(blog.TimeFormat))
	printRatingSummary(p.Ratings)
	fmt.Println("--------------------")
	fmt.Println(p.Content)
	printComments(p.Comments)
}

func printRatingSummary(ratings []blog.Rating) {
	avg, count := summarizeRatings(ratings)
	if count == 0 {
		fmt.Println("Puntaje promedio: N/A (sin votos)")
		return
	}
	fmt.Printf("Puntaje promedio: %.1f (%d votos)\n", avg, count)
}

func printComments(comments []blog.Comment) {
	if len(comments) == 0 {
		fmt.Println()
		fmt.Println("Sin comentarios todavía")
		return
	}
	fmt.Println()
	fmt.Println("Comentarios:")
	for i, c := range comments {
		printComment(i+1, c)
	}
}

func printComment(index int, comment blog.Comment) {
	fmt.Printf("%d) %s (%s)\n", index, comment.Author, comment.CreatedAt.Format(blog.TimeFormat))
	fmt.Println(comment.Content)
	fmt.Println("--------------------")
}

func printRatings(ratings []blog.Rating) {
	if len(ratings) == 0 {
		fmt.Println()
		fmt.Println("Sin puntajes todavía")
		return
	}
	fmt.Println()
	fmt.Println("Puntajes registrados:")
	for i, r := range ratings {
		printRating(i+1, r)
	}
}

func printRating(index int, rating blog.Rating) {
	fmt.Printf("%d) ⭐ %d (%s)\n", index, rating.Score, rating.CreatedAt.Format(blog.TimeFormat))
	fmt.Println("--------------------")
}

func summarizeRatings(ratings []blog.Rating) (float64, int) {
	if len(ratings) == 0 {
		return 0, 0
	}
	total := 0
	for _, r := range ratings {
		total += r.Score
	}
	avg := float64(total) / float64(len(ratings))
	return avg, len(ratings)
}
