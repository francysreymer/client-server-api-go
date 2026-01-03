package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type CotacaoResposta struct {
	Bid string `json:"bid"`
}

func main() {
	// Contexto com timeout de 300ms para receber resultado do servidor
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	// Criar requisição HTTP com contexto
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		log.Fatalf("Erro ao criar requisição: %v", err)
	}

	// Executar requisição
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Fatalf("Timeout ao receber resultado do servidor (300ms excedido): %v", err)
		}
		log.Fatalf("Erro ao executar requisição: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("Servidor retornou status %d: %s", resp.StatusCode, string(body))
	}

	// Decodificar resposta JSON
	var cotacao CotacaoResposta
	if err := json.NewDecoder(resp.Body).Decode(&cotacao); err != nil {
		log.Fatalf("Erro ao decodificar resposta: %v", err)
	}

	// Salvar cotação no arquivo
	conteudo := fmt.Sprintf("Dólar: %s", cotacao.Bid)
	if err := os.WriteFile("cotacao.txt", []byte(conteudo), 0644); err != nil {
		log.Fatalf("Erro ao salvar arquivo: %v", err)
	}

	fmt.Printf("Cotação salva com sucesso: %s\n", cotacao.Bid)
}
