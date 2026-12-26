package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "technical writer", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "readFile", Description: "Читает текстовый файл по указанному пути и возвращает его содержимое"}, readFile)
	mcp.AddTool(server, &mcp.Tool{Name: "listFiles", Description: "Читает директорию и возвращает имена файлов в ней"}, listFiles)
	mcp.AddTool(server, &mcp.Tool{Name: "saveReport", Description: "Создаёт файл и помещает в него переданный текст"}, saveReport)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
