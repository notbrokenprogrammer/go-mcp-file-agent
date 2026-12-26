package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ollama/ollama/api"
)

func main() {
	// Создал клиента, но уже модели
	cl, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}
	// Задачи и запросы:
	messages := []api.Message{
		{
			Role:    "system",
			Content: "Твоя задача открывать файл по заданному пути и составлять краткий файл описывающий код, написанный в этой директории",
		},
		{
			Role:    "user",
			Content: "составь мне краткий файл о коде что в директории по пути cmd",
		},
	}
	// Создали контекст
	ctx := context.Background()
	req := &api.ChatRequest{
		Model:    "qwen3:14b-q4_K_M",
		Messages: messages,
	}

	// Передаём запрос модели
	err = cl.Chat(ctx, req, func(resp api.ChatResponse) error {
		fmt.Print(resp.Message.Content)
		return nil
	})
	// Create a new client, with no features.
	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-client", Version: "v1.0.0"}, nil)

	// Вызвали скомпилированный файл -> прослушивание
	cmd := exec.Command("./bin/mcp-server")
	cmd.Stderr = os.Stderr // Чтобы ошибки показывались в нашем терминале

	// Транспорт - способ обмена клиента с сервером
	// Позволяет общаться между сервером и клиентом через stdin и stdout
	transport := &mcp.CommandTransport{Command: cmd}

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	// Получение описания инструментов от MPC сервера
	// Нужно преобразовать из формата MCP в json и передать в req.tools и тогда
	// инструменты будут подключены
	// получить можно как описано ниже через ListTools

	toolsResult, err := session.ListTools(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, tool := range toolsResult.Tools {
		ollamaTool := api.Tool{
			Type: "function",
			Function: api.ToolFunction{
				Name:        tool.Name,
				Description: tool.Description,
			},
		}
		// Преобразование MCP -> JSON
		data, err := json.Marshal(tool.InputSchema)
		if err != nil {
			log.Fatal(err)
		}

		// JSON → схема аргументов Ollama
		err = json.Unmarshal(data, &ollamaTool.Function.Parameters)
		if err != nil {
			log.Fatal(err)
		}
		req.Tools = append(req.Tools, ollamaTool)

	}

	// Call a tool on the server.
	paramsRead := &mcp.CallToolParams{
		Name:      "readFile",
		Arguments: map[string]any{"name": "text.txt"},
	}
	// Name: "listFiles",
	// 	Arguments: map[string]any{"name": "cmd"},

	resRead, err := session.CallTool(ctx, paramsRead)
	if err != nil {
		log.Fatalf("CallTool failed: %v", err)
	}
	if resRead.IsError {
		log.Fatal("tool failed")
	}
	for _, c := range resRead.Content {
		if text, ok := c.(*mcp.TextContent); ok {
			log.Print(text.Text)
		}
	}

	paramsList := &mcp.CallToolParams{
		Name:      "listFiles",
		Arguments: map[string]any{"name": "cmd"},
	}

	resList, err := session.CallTool(ctx, paramsList)
	if err != nil {
		log.Fatalf("CallTool failed: %v", err)
	}
	if resList.IsError {
		log.Fatal("tool failed")
	}
	for _, c := range resList.Content {
		if name, ok := c.(*mcp.TextContent); ok {
			log.Print(name.Text)
		}
	}

	paramsSaveReport := &mcp.CallToolParams{
		Name: "saveReport",
		Arguments: map[string]any{
			"name": "test.txt",
			"text": "qwerty",
		},
	}
	resSaveReport, err := session.CallTool(ctx, paramsSaveReport)
	if err != nil {
		log.Fatalf("CallTool failed: %v", err)
	}
	if resSaveReport.IsError {
		log.Fatal("tool failed")
	}

	for _, c := range resSaveReport.Content {
		if text, ok := c.(*mcp.TextContent); ok {
			log.Print(text.Text)
		}
	}

}
