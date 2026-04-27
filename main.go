/*
============================================================
ZERNYX Service Checker
Archivo: main.go

Desarrollo realizado por Matías Frutos
a través de ZERNYX Studio Digital.

Descripción:
Herramienta de consola en Go para verificar disponibilidad
de servicios web, APIs, páginas y endpoints.

Funciones:
- Lee URLs desde urls.txt
- Verifica estado HTTP
- Mide tiempo de respuesta
- Detecta OK / WARNING / DOWN
- Muestra resumen en consola
- Genera reporte TXT en carpeta reports
============================================================
*/

package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ServiceResult struct {
	URL            string
	StatusCode     int
	StatusText     string
	ResponseTimeMs int64
	OK             bool
	ErrorMessage    string
	CheckedAt      time.Time
}

const (
	appName        = "ZERNYX Service Checker"
	urlsFile       = "urls.txt"
	reportsFolder  = "reports"
	requestTimeout = 8 * time.Second
)

func main() {
	clearScreen()
	printHeader()

	ensureUrlsFile()
	ensureReportsFolder()

	urls, err := readUrls(urlsFile)
	if err != nil {
		printError("No se pudo leer urls.txt: " + err.Error())
		waitExit()
		return
	}

	if len(urls) == 0 {
		printWarning("No hay URLs configuradas en urls.txt")
		fmt.Println()
		fmt.Println("Agregá una URL por línea. Ejemplo:")
		fmt.Println("https://google.com")
		fmt.Println("https://mi-api.com/health")
		waitExit()
		return
	}

	fmt.Println("Iniciando diagnóstico de servicios...")
	fmt.Println()

	results := make([]ServiceResult, 0, len(urls))

	for index, url := range urls {
		fmt.Printf("[%d/%d] Verificando: %s\n", index+1, len(urls), url)

		result := checkService(url)
		results = append(results, result)

		printResult(result)
		fmt.Println()
	}

	printSummary(results)

	reportPath, err := saveReport(results)
	if err != nil {
		printError("No se pudo generar el reporte: " + err.Error())
		waitExit()
		return
	}

	fmt.Println()
	printSuccess("Reporte generado correctamente:")
	fmt.Println(reportPath)

	waitExit()
}

func printHeader() {
	fmt.Println("============================================================")
	fmt.Println(" ZERNYX SERVICE CHECKER")
	fmt.Println(" Monitoreo rápido de URLs, APIs y servicios web")
	fmt.Println("============================================================")
	fmt.Println()
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func ensureUrlsFile() {
	if fileExists(urlsFile) {
		return
	}

	content := `# ZERNYX Service Checker
# Agregá una URL por línea.
# Las líneas que empiezan con # se ignoran.

https://google.com
https://github.com
https://example.com
`

	_ = os.WriteFile(urlsFile, []byte(content), 0644)
}

func ensureReportsFolder() {
	if !fileExists(reportsFolder) {
		_ = os.MkdirAll(reportsFolder, 0755)
	}
}

func readUrls(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "#") {
			continue
		}

		if !strings.HasPrefix(line, "http://") && !strings.HasPrefix(line, "https://") {
			line = "https://" + line
		}

		urls = append(urls, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return urls, nil
}

func checkService(url string) ServiceResult {
	start := time.Now()

	result := ServiceResult{
		URL:       url,
		CheckedAt: time.Now(),
	}

	client := &http.Client{
		Timeout: requestTimeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
			},
		},
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		result.ResponseTimeMs = time.Since(start).Milliseconds()
		result.OK = false
		result.StatusText = "ERROR"
		result.ErrorMessage = err.Error()
		return result
	}

	req.Header.Set("User-Agent", "ZERNYX-Service-Checker/1.0")

	resp, err := client.Do(req)
	result.ResponseTimeMs = time.Since(start).Milliseconds()

	if err != nil {
		result.OK = false
		result.StatusText = "DOWN"
		result.ErrorMessage = err.Error()
		return result
	}

	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.StatusText = http.StatusText(resp.StatusCode)

	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		result.OK = true
		return result
	}

	if resp.StatusCode >= 300 && resp.StatusCode <= 399 {
		result.OK = true
		result.StatusText = "REDIRECT"
		return result
	}

	result.OK = false

	if resp.StatusCode >= 400 && resp.StatusCode <= 499 {
		result.StatusText = "CLIENT ERROR"
	}

	if resp.StatusCode >= 500 {
		result.StatusText = "SERVER ERROR"
	}

	return result
}

func printResult(result ServiceResult) {
	statusLabel := getStatusLabel(result)

	fmt.Printf("Estado: %s\n", statusLabel)
	fmt.Printf("Código HTTP: %d\n", result.StatusCode)
	fmt.Printf("Tiempo respuesta: %d ms\n", result.ResponseTimeMs)

	if result.ErrorMessage != "" {
		fmt.Printf("Detalle: %s\n", result.ErrorMessage)
	}
}

func getStatusLabel(result ServiceResult) string {
	if result.OK && result.ResponseTimeMs <= 1200 {
		return "OK"
	}

	if result.OK && result.ResponseTimeMs > 1200 {
		return "OK LENTO"
	}

	return "DOWN"
}

func printSummary(results []ServiceResult) {
	total := len(results)
	ok := 0
	slow := 0
	down := 0

	for _, result := range results {
		if result.OK && result.ResponseTimeMs <= 1200 {
			ok++
			continue
		}

		if result.OK && result.ResponseTimeMs > 1200 {
			slow++
			continue
		}

		down++
	}

	fmt.Println("============================================================")
	fmt.Println(" RESUMEN EJECUTIVO")
	fmt.Println("============================================================")
	fmt.Printf("Total servicios: %d\n", total)
	fmt.Printf("OK: %d\n", ok)
	fmt.Printf("OK lento: %d\n", slow)
	fmt.Printf("DOWN / Error: %d\n", down)

	if down > 0 {
		fmt.Println()
		printWarning("Hay servicios caídos o con error. Revisar reporte.")
	} else {
		fmt.Println()
		printSuccess("Todos los servicios respondieron. El lunes puede continuar.")
	}
}

func saveReport(results []ServiceResult) (string, error) {
	now := time.Now()

	fileName := fmt.Sprintf(
		"service-report-%s.txt",
		now.Format("2006-01-02-15-04-05"),
	)

	path := filepath.Join(reportsFolder, fileName)

	var builder strings.Builder

	builder.WriteString("============================================================\n")
	builder.WriteString("ZERNYX SERVICE CHECKER · REPORTE\n")
	builder.WriteString("============================================================\n")
	builder.WriteString("Fecha: " + now.Format("02/01/2006 15:04:05") + "\n")
	builder.WriteString("Herramienta: " + appName + "\n")
	builder.WriteString("Timeout: " + requestTimeout.String() + "\n")
	builder.WriteString("============================================================\n\n")

	total := len(results)
	ok := 0
	slow := 0
	down := 0

	for _, result := range results {
		if result.OK && result.ResponseTimeMs <= 1200 {
			ok++
		} else if result.OK && result.ResponseTimeMs > 1200 {
			slow++
		} else {
			down++
		}
	}

	builder.WriteString("RESUMEN\n")
	builder.WriteString("------------------------------------------------------------\n")
	builder.WriteString(fmt.Sprintf("Total servicios: %d\n", total))
	builder.WriteString(fmt.Sprintf("OK: %d\n", ok))
	builder.WriteString(fmt.Sprintf("OK lento: %d\n", slow))
	builder.WriteString(fmt.Sprintf("DOWN / Error: %d\n", down))
	builder.WriteString("\n")

	builder.WriteString("DETALLE\n")
	builder.WriteString("------------------------------------------------------------\n\n")

	for index, result := range results {
		builder.WriteString(fmt.Sprintf("[%d] %s\n", index+1, result.URL))
		builder.WriteString(fmt.Sprintf("Estado: %s\n", getStatusLabel(result)))
		builder.WriteString(fmt.Sprintf("Código HTTP: %d\n", result.StatusCode))
		builder.WriteString(fmt.Sprintf("Texto estado: %s\n", result.StatusText))
		builder.WriteString(fmt.Sprintf("Tiempo respuesta: %d ms\n", result.ResponseTimeMs))
		builder.WriteString(fmt.Sprintf("Fecha control: %s\n", result.CheckedAt.Format("02/01/2006 15:04:05")))

		if result.ErrorMessage != "" {
			builder.WriteString(fmt.Sprintf("Error: %s\n", result.ErrorMessage))
		}

		builder.WriteString("\n")
	}

	builder.WriteString("============================================================\n")
	builder.WriteString("FIN DEL REPORTE\n")
	builder.WriteString("============================================================\n")

	err := os.WriteFile(path, []byte(builder.String()), 0644)
	if err != nil {
		return "", err
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return path, nil
	}

	return absolutePath, nil
}

func printSuccess(message string) {
	fmt.Println("[OK] " + message)
}

func printWarning(message string) {
	fmt.Println("[AVISO] " + message)
}

func printError(message string) {
	fmt.Println("[ERROR] " + message)
}

func waitExit() {
	fmt.Println()
	fmt.Println("Presioná ENTER para salir...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}