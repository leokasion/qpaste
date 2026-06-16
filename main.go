package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"mime/multipart" // Keep this for uploadToDebian and uploadToPstMoe
	"net/http"
	"os"
)

func main() {
	// 1. Define and parse CLI flags (Default is now empty "")
	target := flag.String("target", "", "Target destination: 'debian', 'pasters', 'moe' or 'httpbin'")
	flag.Parse()

	// CRITICAL FIX: Stop execution and throw an error if no target flag was explicitly passed
	if *target == "" {
		fmt.Fprintln(os.Stderr, "[Error] Missing required parameter: You must specify a target destination using the --target flag.")
		fmt.Fprintln(os.Stderr, "Usage: qpaste --target=<backend> [file]")
		fmt.Fprintln(os.Stderr, "Available backends: 'debian', 'pasters', 'moe', 'httpbin'")
		os.Exit(1)
	}

	fmt.Printf("[qpaste] Target backend selected: %s\n", *target)

	// 2. Resolve ingestion path
	var inputData []byte
	var err error

	if len(flag.Args()) > 0 {
		filename := flag.Arg(0)
		fmt.Printf("[qpaste] Reading payload from file: %s\n", filename)
		inputData, err = os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[Error] Failed to read file: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Println("[qpaste] No file argument detected. Reading from pipeline stdin...")
		inputData, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[Error] Failed to read stdin: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Printf("[qpaste] Total payload size read: %d bytes\n", len(inputData))

	if len(inputData) == 0 {
		fmt.Fprintln(os.Stderr, "[Error] Aborting: Payload content is completely empty.")
		os.Exit(1)
	}

	// 3. Route target payload mechanics
	switch *target {
	case "debian":
		err = uploadToDebian(inputData)
	case "pasters":
		err = uploadToPasteRs(inputData)
	case "moe":
		err = uploadToPstMoe(inputData)
	case "httpbin":
		err = uploadToHttpbin(inputData)
	default:
		fmt.Fprintf(os.Stderr, "[Error] Unknown target specified: %s\n", *target)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "[Error] Transmission failure: %v\n", err)
		os.Exit(1)
	}
}

func uploadToDebian(data []byte) error {
	var payloadBuffer bytes.Buffer
	writer := multipart.NewWriter(&payloadBuffer)

	formFields := map[string]string{
		"poster": "qpaste_cli",
		"syntax": "text",
		"expire": "86400", // 1 day
	}

	for key, val := range formFields {
		if err := writer.WriteField(key, val); err != nil {
			return fmt.Errorf("failed to write form field %s: %w", key, err)
		}
	}

	part, err := writer.CreateFormField("code")
	if err != nil {
		return fmt.Errorf("failed to initialize multipart data boundary: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return fmt.Errorf("failed to stream payload into form field: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to finalize multipart boundary configuration: %w", err)
	}

	fmt.Println("[qpaste] Dispatching multipart form data payload to paste.debian.net...")
	req, err := http.NewRequest("POST", "https://paste.debian.net", &payloadBuffer)
	if err != nil {
		return fmt.Errorf("failed to build client HTTP structure: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("network layer drop: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return fmt.Errorf("remote engine returned unexpected status code: %s", resp.Status)
	}

	fmt.Printf("[Success] Remote transaction complete. Target URL: %s\n", resp.Request.URL.String())
	return nil
}

func uploadToHttpbin(data []byte) error {
	fmt.Println("[qpaste] Dispatching raw stream to httpbin endpoint...")
	req, err := http.NewRequest("POST", "https://httpbin.org/post", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "text/plain")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("\n--- [Baseline Verification Sync] ---")
	fmt.Println(string(body))
	return nil
}

func uploadToPasteRs(data []byte) error {
	fmt.Println("[qpaste] Dispatching raw stream to paste.rs...")
	
	req, err := http.NewRequest("POST", "https://paste.rs", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to build client HTTP structure: %w", err)
	}

	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("User-Agent", "qpaste/1.0")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("network layer drop: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("remote engine returned unexpected status code: %s", resp.Status)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read transaction response: %w", err)
	}

	cleanURL := bytes.TrimSpace(respBody)
	fmt.Printf("[Success] Remote transaction complete. Target URL: %s\n", string(cleanURL))
	return nil
}

func uploadToPstMoe(data []byte) error {
	var payloadBuffer bytes.Buffer
	writer := multipart.NewWriter(&payloadBuffer)

	part, err := writer.CreateFormField("content")
	if err != nil {
		return fmt.Errorf("failed to initialize multipart data boundary: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return fmt.Errorf("failed to stream payload into data boundary: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to finalize multipart configuration: %w", err)
	}

	fmt.Println("[qpaste] Dispatching payload to pst.moe...")
	req, err := http.NewRequest("POST", "https://pst.moe/paste", &payloadBuffer)
	if err != nil {
		return fmt.Errorf("failed to build client HTTP structure: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("User-Agent", "curl/7.82.0")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("network layer drop: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("remote engine returned unexpected status code: %s", resp.Status)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read transaction response: %w", err)
	}

	cleanURL := bytes.TrimSpace(respBody)
	fmt.Printf("[Success] Remote transaction complete. Target URL: %s\n", string(cleanURL))
	return nil
}