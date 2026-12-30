package main

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"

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
	Name string `json:"name"`
	Status Status `json:"status"`
	Filepath string `json:"-"`
	Progress float64 `json:"progress"`
}


//make permite criar um map de uma struct vazio 
//OLD-var m.jobs = make(map[uuid.UUID]Job)

//ET10 - cria um manager junto com um mutux para proteger o mapa de race condition
type JobsManager struct{
	jobsMU sync.RWMutex //o RWMutex se diferencia do mutex normal pois permite multiplas leituras, ele só trava na escrita
	jobs map[uuid.UUID]Job
}

func NewJobManager() *JobsManager{
	return &JobsManager{
		jobs: make(map[uuid.UUID]Job),
	}
}

//ET10 - todas as funçõs são associadas ao manager a partir de agora 

func (m *JobsManager) createNewJob(url string,name string) uuid.UUID{
	name = checkName(name)
	j := Job{
		ID: uuid.New(),
		URL: url,
		Status: StatusPending,
		Name: name,
		Progress: 0.0,
	}
	
	m.jobsMU.Lock()//locka para escrita na tabela 
	defer m.jobsMU.Unlock() //o defer agenda a execução dessa função até que a função onde ele esta retorne 
	m.jobs[j.ID] = j 
	return j.ID
}

func (m *JobsManager) getJob(ID uuid.UUID) (Job,bool){
	// quando a chave não existe no map o mapa retorna uma instacia vazia do tipo definido,nesse caso um job vazio
	m.jobsMU.RLock()
	defer m.jobsMU.RUnlock()

	job,existe := m.jobs[ID] 
	return job,existe
}

func (m *JobsManager) setJobFilepath(id uuid.UUID, path string) bool{
	m.jobsMU.Lock()
	defer m.jobsMU.Unlock()
	
	job, existe := m.jobs[id]
	if !existe{
		return false
	}
	

	job.Filepath = path
	m.jobs[id] = job
	return true
}

func (m *JobsManager) markJobRunning(id uuid.UUID) bool {
	m.jobsMU.Lock()
	defer m.jobsMU.Unlock()
	
	job, ok := m.jobs[id]
	if !ok || job.Status != StatusPending{
		return false 
	}

	job.Status = StatusRunning
	m.jobs[id] = job
	return true
}

func (m *JobsManager) markJobCompleted(id uuid.UUID) bool {
	m.jobsMU.Lock()
	defer m.jobsMU.Unlock()

	job, ok := m.jobs[id]
	if !ok || job.Status != StatusRunning{
		return false 
	}

	job.Status = StatusCompleted
	m.jobs[id] = job
	return true
}

//se o status já é falso ou JA FOI SUCESSO ele retorna false
func (m *JobsManager) markJobFailed(id uuid.UUID) bool {	
	m.jobsMU.Lock()
	defer m.jobsMU.Unlock()

	job, ok := m.jobs[id]
	if !ok || (job.Status != StatusPending && job.Status != StatusRunning) {
		return false
	}

	job.Status = StatusFailed
	m.jobs[id] = job
	return true
}

//ET12 - adiciona um callback na chamada do Downloader para que processJob consiga atualizar o progress do job 
func (m *JobsManager) processJob(id uuid.UUID,url string) error{
	//fmt.Printf("Iniciando o Download URL:[ %s ]\n",url)
	if !m.markJobRunning(id){
		return errors.New("Error ao tentar rodar o JOB")
	}
	
	//ET13 - trocar o nome string com id como nome interno para evitar duplicidade de arquivos 
	path, err := Downloader(url,id.String(),func(percentual float64){
		m.setJobProgress(id,percentual)})//Golang estudar melhor funções anonimas e callback

	if err != nil {
		m.markJobFailed(id)
		return err
	}

	existe := m.setJobFilepath(id,path)
	if !existe {
		m.markJobFailed(id) 
		return errors.New("Error ao tentar salvar o caminho no job")
	}

	if !m.markJobCompleted(id){
		return errors.New("Error no JOB") 
	}

	return nil
}

func (m *JobsManager) setJobProgress(id uuid.UUID, percentual float64){
	m.jobsMU.Lock()
	defer m.jobsMU.Unlock()

	job, ok := m.jobs[id]
	if !ok{
		return 
	}

	job.Progress = percentual
	m.jobs[id] = job 
}
	

//et13 - função auxiliar para verificação 

func checkName(name string) string{
	name = strings.TrimSpace(name)
	ext := filepath.Ext(name)

	if strings.EqualFold(ext, ".webm") {
		name = strings.TrimSpace(strings.TrimSuffix(name,ext))
	}

	if name == ""{
		return "Nome-Generico"
	}
	return name 
}

	
	

