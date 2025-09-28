package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	e "main/internal/entity"
	l "main/internal/loader"
	"os"
	"sync"
)

type TaskService struct {
	Tasks map[string]*e.FileInfo
	Mu    sync.Mutex
}

func NewTaskService() *TaskService {
	return &TaskService{
		Tasks: make(map[string]*e.FileInfo),
	}
}

func (t *TaskService) Downloads(ctx context.Context, files []e.FileInfo) {
	for i := range files {
		fi := &files[i]

		t.Mu.Lock()
		t.Tasks[fi.Filename] = fi
		t.Mu.Unlock()

		go func(fi *e.FileInfo) {
			fi.StatusFile = e.StatusLoading
			err := l.DownloadFile(fi)
			if err != nil {
				fi.StatusFile = e.StatusError
				return
			}
			fi.StatusFile = e.StatusDone
		}(fi)
	}
}

func (t *TaskService) Status(filename string) (*e.FileInfo, bool) {
	t.Mu.Lock()
	defer t.Mu.Unlock()
	fi, ok := t.Tasks[filename]
	return fi, ok
}

func (t *TaskService) Restart() {
	t.Mu.Lock()
	defer t.Mu.Unlock()

	f, err := os.Open("tasks.json")
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		log.Printf("error open tasks.json: %v", err)
		return
	}
	defer f.Close()

	decoder := json.NewDecoder(f)
	tasks := make(map[string]*e.FileInfo)
	if err := decoder.Decode(&tasks); err != nil {
		log.Printf("error decode tasks.json: %v", err)
		return
	}
	t.Tasks = tasks
	log.Println("tasks restored from tasks.json")

	for i := range t.Tasks {
		if t.Tasks[i].StatusFile != e.StatusDone {
			err := l.DownloadFile(t.Tasks[i])
			if err != nil {
				t.Tasks[i].StatusFile = e.StatusError
				return
			}
		}
	}

}

func (t *TaskService) Shutdown(ctx context.Context) error {
	t.Mu.Lock()
	defer t.Mu.Unlock()

	f, err := os.Create("tasks.json")
	if err != nil {
		return fmt.Errorf("error create tasks.json: %w", err)
	}
	defer f.Close()

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(t.Tasks); err != nil {
		return fmt.Errorf("error encode tasks.json: %w", err)
	}

	log.Println("tasks saved to tasks.json")
	return nil
}

/*
https://avatarko.ru/img/kartinka/33/multfilm_lyagushka_32117.jpg, https://kartinki.pics/uploads/posts/2022-03/1647297159_1-kartinkin-net-p-stich-kartinki-na-oboi-1.png, https://i.pinimg.com/736x/6c/fd/40/6cfd40bfdff3b2656f0ef656199d7fd9.jpg, https://i.pinimg.com/originals/8f/c0/3c/8fc03cd2d1faecaf51de1a6eeeeeaf23.jpg, https://newphoto.club/uploads/posts/2022-11/1669651427_1-newphoto-club-p-milie-oboi-s-stichem-rozovie-1.jpg, https://axiomabio.com/pdf/test.pdf

*/
