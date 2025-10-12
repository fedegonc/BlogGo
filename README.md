# BlogGo

Aplicación de línea de comandos (CLI) en Go para gestionar un blog en memoria.

## Requisitos
- Go 1.21+ (recomendado)
- Git (opcional, para clonar y versionar)

## Instalación
Clona el repositorio y entra al directorio del proyecto:

```bash
git clone https://github.com/fedegonc/BlogGo.git
cd BlogGo
```

Si ya tienes los archivos localmente, asegúrate de estar en el directorio raíz del proyecto:

```bash
cd c:/Users/gonca/OneDrive/Desktop/BlogGo
```

## Ejecución
Ejecuta la aplicación directamente con Go:

```bash
go run main.go
```

## Uso
El menú principal permite:
- Listar posts.
- Crear un post.
- Ver un post por ID (detalle, comentarios y puntaje promedio).
- Agregar un comentario a un post.
- Puntuar un post (1 a 5).

Los datos se mantienen en memoria durante la ejecución.

## Estructura del proyecto
- `main.go`: punto de entrada. Inicializa el blog y arranca la CLI.
- `blog/blog.go`: lógica de dominio (posts, comentarios, puntuaciones).
- `cli/cli.go`: interacción por consola (menú, entradas de usuario, salidas).

## Comandos útiles
Inicializar repositorio y subir a GitHub:

```bash
git init
git remote add origin https://github.com/fedegonc/BlogGo.git
git add .
git commit -m "feat: comentarios y puntuaciones en CLI"
git branch -M main
git push -u origin main
```

## Licencia
Este proyecto se distribuye con fines educativos. Añade una licencia si corresponde.
