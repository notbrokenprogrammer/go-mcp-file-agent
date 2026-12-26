package main

import (
	"context"
	"fmt"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type InputReadFile struct {
	Name string `json:"name" jsonschema:"Путь файла, который нужно обработать"`
}

type OutputReadFile struct {
	Answer string `json:"answer" jsonschema:"Текст нашего файла"`
}

func readFile(ctx context.Context, req *mcp.CallToolRequest, input InputReadFile) (
	*mcp.CallToolResult,
	OutputReadFile,
	error) {
	data, err := os.ReadFile(input.Name)
	if err != nil {
		return nil, OutputReadFile{Answer: ""}, err
	}

	return nil, OutputReadFile{Answer: string(data)}, nil
}

type InputListFile struct {
	Name string `json:"name" jsonschema:"Путь директории, который нужно обработать"`
}

type OutputListFile struct {
	Answer string `json:"answer" jsonschema:"Имена файлов из директории"`
}

func listFiles(ctx context.Context, req *mcp.CallToolRequest, input InputListFile) (
	*mcp.CallToolResult,
	OutputListFile,
	error) {
	info, err := os.Stat(input.Name)
	if err != nil {
		return nil, OutputListFile{Answer: ""}, fmt.Errorf("Ошибка получения данных файла")
	}
	if !info.IsDir() {
		return nil, OutputListFile{Answer: ""}, fmt.Errorf("путь %s не является директорией", input.Name)
	}

	dir, err := os.Open(input.Name)
	if err != nil {
		return nil, OutputListFile{Answer: ""}, fmt.Errorf("Ошибка открытия файла")
	}
	defer dir.Close()

	var files string
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, OutputListFile{Answer: ""}, fmt.Errorf("Ошибка извлечения данных")
	}
	for _, entry := range entries {
		files += entry.Name() + "\n"
	}
	return nil, OutputListFile{Answer: files}, nil
}

type InputSaveReport struct {
	Name string `json:"name" jsonschema:"Путь к файлу, который нужно создать"`
	Text string `json:"text" jsonschema:"Текст, который нужно поместить в созданный файл"`
}

type OutputSaveReport struct {
	Answer string `json:"answer" jsonschema:"Имена файлов из директории"`
}

func saveReport(ctx context.Context, req *mcp.CallToolRequest, input InputSaveReport) (
	*mcp.CallToolResult,
	OutputSaveReport,
	error) {
	file, err := os.Create(input.Name)
	if err != nil {
		return nil, OutputSaveReport{Answer: ""}, fmt.Errorf("Ошибка создания файла")
	}
	defer file.Close()

	_, err = file.WriteString(input.Text)
	if err != nil {
		return nil, OutputSaveReport{Answer: ""}, fmt.Errorf("Ошибка записи в созданный файл")
	}
	return nil, OutputSaveReport{Answer: "Отчёт сохранён в " + input.Name}, nil

}
