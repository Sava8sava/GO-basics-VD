package main

import (
	"github.com/google/uuid"
)

// a p objeto fila recebe os valores do canal, sendo esse canal uma estrutura de dados que
// server como uma fila para goroutines, nesse caso o canal recebe os id dos jobs
func runWorker(fila <-chan uuid.UUID, manager *JobsManager) {
	for id := range fila {
		job,existe := manager.getJob(id)
		
		if !existe{
			continue 
		}

		err := manager.processJob(id,job.URL,job.Name)
		if err != nil{
			continue
		}
	}
}
