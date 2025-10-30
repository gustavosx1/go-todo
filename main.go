package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
)

type Todo struct {
	ID        int
	Titulo    string
	Descricao string
	Completo  bool
}

var ctx = context.Background()

func main() {
	conn, err := pgx.Connect(ctx, "postgres://postgres:1234@localhost:5432/gotodo?sslmode=disable")
	if err != nil {
		log.Fatalf("Erro ao conectar com o banco de dados: %v ", err)
	} else {
		log.Println("Conectado ao servidor com Sucesso!!")
	}
	defer conn.Close(ctx)

	_, err = conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS todos(
			id SERIAL PRIMARY KEY,
			titulo TEXT NOT NULL,
			descricao TEXT NOT NULL,
			completo BOOL NOT NULL DEFAULT FALSE);
		`)
	if err != nil {
		log.Printf("Erro ao criar tabela, provavelmente já existe: %v", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		indexHandler(w, r, conn)
	})

	http.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {
		createHandler(w, r, conn)
	})
	http.HandleFunc("/update/", func(w http.ResponseWriter, r *http.Request) {
		updateHandler(w, r, conn)
	})

	http.HandleFunc("/toggle/", func(w http.ResponseWriter, r *http.Request) {
		togleHandler(w, r, conn)
	})
	http.HandleFunc("/delete/", func(w http.ResponseWriter, r *http.Request) {
		deleteHandler(w, r, conn)
	})
	log.Println("Servidor rodando na porta 8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Printf("Erro ao iniciar o servidor: %v ", err)
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {
	rows, err := conn.Query(ctx, "SELECT id, titulo, descricao, completo FROM todos ORDER BY id")
	if err != nil {
		http.Error(w, "Erro ao buscar todos: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var t Todo
		err := rows.Scan(&t.ID, &t.Titulo, &t.Descricao, &t.Completo)
		if err != nil {
			http.Error(w, "Erro ao ler dados: "+err.Error(), http.StatusInternalServerError)
			return
		}
		todos = append(todos, t)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Erro após iterar linhas: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	if err := tmpl.Execute(w, todos); err != nil {
		log.Printf("Erro ao passar o template para html: %v", err)
	}
}

func createHandler(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {
	if r.Method != "POST" {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Erro ao pegar o formulário"+err.Error(), http.StatusBadRequest)
		return
	}

	titulo := r.FormValue("titulo")
	descricao := r.FormValue("descricao")

	if titulo == "" {
		http.Error(w, "Erro, titulo é obrigatório", http.StatusBadRequest)
		return
	}

	_, err := conn.Exec(ctx, "INSERT INTO todos (titulo, descricao) VALUES ($1, $2)", titulo, descricao)
	if err != nil {
		http.Error(w, "Erro ao inserir o TODO no banco de dados: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func updateHandler(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {
	if r.Method != "POST" {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}
	idStr := r.URL.Path[len("/update/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Id é inválido ou não existe"+err.Error(), http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Erro ao puxar formulário"+err.Error(), http.StatusBadRequest)
		return
	}
	titulo := r.FormValue("titulo")
	descricao := r.FormValue("descricao")
	if titulo == "" {
		http.Error(w, "titulo é obrigatório", http.StatusBadRequest)
	}

	_, err = conn.Exec(ctx, "UPDATE todos SET titulo = $1, descricao = $2 WHERE ID = $3", titulo, descricao, id)
	if err != nil {
		http.Error(w, "Erro ao Fazer o update do Todo:"+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func deleteHandler(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {
	if r.Method != "POST" {
		http.Error(w, "Método incorreto", http.StatusMethodNotAllowed)
		return
	}
	idStr := r.URL.Path[len("/delete/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Erro ao capturar o ID "+err.Error(), http.StatusInternalServerError)
		return
	}
	_, err = conn.Exec(ctx, "DELETE from todos WHERE ID = $1", id)
	if err != nil {
		http.Error(w, "Erro ao deletar o TODO", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func togleHandler(w http.ResponseWriter, r *http.Request, conn *pgx.Conn) {
	if r.Method != "POST" {
		http.Error(w, "Método incorreto utilizado", http.StatusMethodNotAllowed)
		return
	}
	idStr := r.URL.Path[len("/toggle/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Não foi possível encontrar o ID"+err.Error(), http.StatusBadRequest)
		return
	}
	var completo bool
	err = conn.QueryRow(ctx, "SELECT completo FROM todos WHERE id = $1", id).Scan(&completo)
	if err != nil {
		http.Error(w, "Erro ao verificar estado atual"+err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = conn.Exec(ctx, "UPDATE todos SET completo = $1	WHERE id = $2", !completo, id)
	if err != nil {
		http.Error(w, "Não foi possível atualizar o estado"+err.Error(), http.StatusInternalServerError)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
