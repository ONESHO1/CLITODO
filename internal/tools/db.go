package tools

import (
	"encoding/csv"
	"os"
	"strconv"
	"time"
)

const FilePath = "CLITODO_tasks.csv"

type TaskRecord struct {
	Title       string
	Description string
	Completed   bool
	Tag         string
	Created     time.Time
}

func Load() ([]TaskRecord, error) {
	file, err := os.Open(FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []TaskRecord{}, nil 
		}
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var tasks []TaskRecord
	for _, record := range records[1:] {
		completed, _ := strconv.ParseBool(record[2])
		created, _ := time.Parse(time.RFC3339, record[4])
		
		if !completed {
			tasks = append(tasks, TaskRecord{
				Title:       record[0],
				Description: record[1],
				Completed:   completed,
				Tag:         record[3],
				Created:     created,
			})
		}	
	}
	return tasks, nil
}

func Save(records []TaskRecord) error {
	file, err := os.Create(FilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{"title", "description", "completed", "tag", "created"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	for _, task := range records {
		row := []string{
			task.Title,
			task.Description,
			strconv.FormatBool(task.Completed),
			task.Tag,
			task.Created.Format(time.RFC3339),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return nil
}