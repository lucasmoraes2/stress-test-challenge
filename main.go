package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type ReportData struct {
	TotalTime     time.Duration
	TotalRequests int
	SuccessCount  int
	StatusCounts  map[int]int
}

func main() {
	// 1. Parse dos parâmetros da linha de comando (CLI)
	url := flag.String("url", "", "URL do serviço a ser testado.")
	requests := flag.Int("requests", 0, "Número total de requests.")
	concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas.")
	flag.Parse()

	// 2. Validação dos parâmetros
	if *url == "" || *requests <= 0 || *concurrency <= 0 {
		log.Fatalf("Erro: Os parâmetros --url, --requests e --concurrency são obrigatórios e devem ser positivos.")
	}

	if *requests < *concurrency {
		log.Fatalf("Erro: O número total de requests não pode ser menor que o número de chamadas simultâneas.")
	}

	jobs := make(chan struct{}, *requests)
	results := make(chan int, *requests)

	// 3. Inicializa e inicia o teste
	var wg sync.WaitGroup // WaitGroup para esperar todas as goroutines terminarem
	startTime := time.Now()

	// Inicia os workers (goroutines)
	for w := 1; w <= *concurrency; w++ {
		wg.Add(1)
		go worker(w, &wg, *url, jobs, results)
	}

	for j := 0; j < *requests; j++ {
		jobs <- struct{}{}
	}
	close(jobs)

	wg.Wait()
	close(results)

	totalTime := time.Since(startTime)

	// 4. Processa os resultados e gera o relatório
	report := processResults(totalTime, *requests, results)

	// 5. Exibe o relatório final
	printReport(report)
}

func worker(id int, wg *sync.WaitGroup, url string, jobs <-chan struct{}, results chan<- int) {
	defer wg.Done()

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for range jobs {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			results <- 0
			continue
		}

		resp, err := client.Do(req)
		if err != nil {
			results <- 0
			continue
		}

		results <- resp.StatusCode
		resp.Body.Close()
	}
}

func processResults(totalTime time.Duration, totalReqs int, results <-chan int) ReportData {
	report := ReportData{
		TotalTime:     totalTime,
		TotalRequests: totalReqs,
		StatusCounts:  make(map[int]int),
	}

	for statusCode := range results {
		if statusCode == 200 {
			report.SuccessCount++
		}
		report.StatusCounts[statusCode]++
	}

	return report
}

func printReport(r ReportData) {
	fmt.Println("========= Relatório do Teste de Carga =========")
	fmt.Printf("Tempo total gasto na execução: %s\n", r.TotalTime)
	fmt.Printf("Quantidade total de requests realizados: %d\n", r.TotalRequests)
	fmt.Printf("Quantidade de requests com status 200: %d\n", r.SuccessCount)
	fmt.Println("\nDistribuição de outros códigos de status HTTP:")
	for status, count := range r.StatusCounts {
		if status != 200 {
			if status == 0 {
				fmt.Printf(" - Erros do cliente (requests falharam): %d\n", count)
			} else {
				fmt.Printf(" - Status %d: %d\n", status, count)
			}
		}
	}
	fmt.Println("==============================================")
}
