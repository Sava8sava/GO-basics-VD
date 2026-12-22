package main

import (
	"errors"
	"github.com/google/uuid"
)

type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed Status = "failed"
)

type Job struct{
	ID uuid.UUID `json:"id"`
	URL string	`json:"url"`
	Status Status `json:"status"`
	Filepath string `json:"filepath"`
}

//make permite criar um map de uma struct vazio 
var jobsTable = make(map[uuid.UUID]Job)

func createNewJob(url string) uuid.UUID{
	j := Job{
		ID: uuid.New(),
		URL: url,
		Status: StatusPending,
	}
	
	jobsTable[j.ID] = j 
	
	return j.ID
}

func getJob(ID uuid.UUID) (Job,bool){
	// quando a chave não existe no map o mapa retorna uma instacia vazia do tipo definido,nesse caso um job vazio 
	job,existe := jobsTable[ID]
	return job,existe
}

func setJobFilepath(id uuid.UUID, path string) bool{
	job, existe := jobsTable[id]
	if !existe{
		return false
	}

	job.Filepath = path
	jobsTable[id] = job
	return true
}

func markJobRunning(id uuid.UUID) bool {
	job, ok := jobsTable[id]
	if !ok || job.Status != StatusPending{
		return false 
	}

	job.Status = StatusRunning
	jobsTable[id] = job
	return true
}

func markJobCompleted(id uuid.UUID) bool {
	job, ok := jobsTable[id]
	if !ok || job.Status != StatusRunning{
		return false 
	}

	job.Status = StatusCompleted
	jobsTable[id] = job
	return true
}

//se o status já é falso ou JA FOI SUCESSO ele retorna false
func markJobFailed(id uuid.UUID) bool {
	job, ok := jobsTable[id]
	if !ok || (job.Status != StatusPending && job.Status != StatusRunning) {
		return false
	}

	job.Status = StatusFailed
	jobsTable[id] = job
	return true
}

func processJob(id uuid.UUID,url string, name string) error{
	//fmt.Printf("Iniciando o Download URL:[ %s ]\n",url)
	if !markJobRunning(id){
		return errors.New("Error ao tentar rodar o JOB")
	}

	path, err := Downloader(url,name)
	
	if err != nil {
		markJobFailed(id)
		return errors.New(err.Error())
	}

	existe := setJobFilepath(id,path)
	if !existe {
		markJobFailed(id) 
		return errors.New("Error ao tentar salvar o caminho no job")
	}

	if !markJobCompleted(id){
		return errors.New("Error no JOB") 
	}

	return nil
}


	

	

	
	

