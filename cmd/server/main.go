package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type CotacaoResponse struct {
	USDBRL struct {
		Bid string `json:"bid"`
	} `json:"USDBRL"`
}

type CotacaoSimplificada struct {
	Bid string `json:"bid"`
}

func main() {
	// Inicializar banco de dados
	db, err := inicializarBanco()
	if err != nil {
		log.Fatal("Erro ao inicializar banco de dados:", err)
	}
	defer db.Close()

	// Configurar rota
	http.HandleFunc("/cotacao", func(w http.ResponseWriter, r *http.Request) {
		handlerCotacao(w, r, db)
	})

	// Iniciar servidor
	log.Println("Servidor iniciado na porta 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func inicializarBanco() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "cotacoes.db")
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir banco de dados: %w", err)
	}

	// Criar tabela se não existir
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		valor TEXT NOT NULL,
		data_registro DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar tabela: %w", err)
	}

	return db, nil
}

func handlerCotacao(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Contexto com timeout de 200ms para chamada da API externa
	ctxAPI, cancelAPI := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancelAPI()

	// Buscar cotação da API externa
	cotacao, err := buscarCotacaoAPI(ctxAPI)
	if err != nil {
		log.Printf("Erro ao buscar cotação da API: %v", err)
		http.Error(w, "Erro ao buscar cotação", http.StatusInternalServerError)
		return
	}

	// Contexto com timeout de 10ms para persistência no banco
	ctxDB, cancelDB := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancelDB()

	// Persistir no banco de dados
	err = salvarCotacao(ctxDB, db, cotacao.USDBRL.Bid)
	if err != nil {
		log.Printf("Erro ao salvar cotação no banco: %v", err)
		// Continua mesmo se falhar ao salvar, pois o cliente precisa receber a resposta
	}

	// Retornar apenas o valor bid em formato JSON
	resposta := CotacaoSimplificada{
		Bid: cotacao.USDBRL.Bid,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resposta)
}

func buscarCotacaoAPI(ctx context.Context) (*CotacaoResponse, error) {
	// Criar requisição HTTP com contexto
	req, err := http.NewRequestWithContext(ctx, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição: %w", err)
	}

	// Executar requisição
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("timeout ao buscar cotação da API (200ms excedido): %w", err)
		}
		return nil, fmt.Errorf("erro ao executar requisição: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API retornou status %d", resp.StatusCode)
	}

	var cotacao CotacaoResponse
	if err := json.NewDecoder(resp.Body).Decode(&cotacao); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta: %w", err)
	}

	return &cotacao, nil
}

func salvarCotacao(ctx context.Context, db *sql.DB, valor string) error {
	// Verificar se o contexto já expirou antes de tentar inserir
	select {
	case <-ctx.Done():
		return fmt.Errorf("timeout ao salvar cotação no banco (10ms excedido): %w", ctx.Err())
	default:
	}

	// Inserir no banco de dados
	insertSQL := "INSERT INTO cotacoes (valor) VALUES (?)"
	_, err := db.ExecContext(ctx, insertSQL, valor)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("timeout ao salvar cotação no banco (10ms excedido): %w", err)
		}
		return fmt.Errorf("erro ao inserir no banco: %w", err)
	}

	return nil
}
