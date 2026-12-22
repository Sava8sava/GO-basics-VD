package main

import (
	"testing"

	"github.com/google/uuid"
)

func isolateJobsTable(t *testing.T) {
	t.Helper()

	original := jobsTable
	jobsTable = make(map[uuid.UUID]Job)
	t.Cleanup(func() {
		jobsTable = original
	})
}

func TestCreateNewJob(t *testing.T) {
	isolateJobsTable(t)

	const url = "https://youtu.be/example"
	firstID := createNewJob(url)
	secondID := createNewJob(url)

	if firstID == secondID {
		t.Fatal("createNewJob returned the same ID for two different jobs")
	}

	job, ok := getJob(firstID)
	if !ok {
		t.Fatal("created job was not found")
	}
	if job.ID != firstID {
		t.Errorf("job ID = %v, want %v", job.ID, firstID)
	}
	if job.URL != url {
		t.Errorf("job URL = %q, want %q", job.URL, url)
	}
	if job.Status != StatusPending {
		t.Errorf("new job status = %q, want %q", job.Status, StatusPending)
	}
	if job.Filepath != "" {
		t.Errorf("new job filepath = %q, want empty", job.Filepath)
	}
}

func TestGetJobNotFound(t *testing.T) {
	isolateJobsTable(t)

	job, ok := getJob(uuid.New())
	if ok {
		t.Fatal("getJob reported success for an unknown ID")
	}
	if job.ID != uuid.Nil {
		t.Errorf("missing job ID = %v, want zero UUID", job.ID)
	}
}

func TestJobSuccessfulStatusTransitions(t *testing.T) {
	isolateJobsTable(t)

	id := createNewJob("https://youtu.be/example")
	if !markJobRunning(id) {
		t.Fatal("could not transition pending job to running")
	}

	if !markJobCompleted(id) {
		t.Fatal("could not transition running job to completed")
	}

	job, ok := getJob(id)
	if !ok {
		t.Fatal("completed job was not found")
	}
	if job.Status != StatusCompleted {
		t.Errorf("job status = %q, want %q", job.Status, StatusCompleted)
	}
}

func TestJobFailedStatusTransitions(t *testing.T) {
	tests := []struct {
		name       string
		failWhile  Status
		startFirst bool
	}{
		{name: "fails while pending", failWhile: StatusPending},
		{name: "fails while running", failWhile: StatusRunning, startFirst: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateJobsTable(t)
			id := createNewJob("https://youtu.be/example")
			if tt.startFirst && !markJobRunning(id) {
				t.Fatal("could not transition pending job to running")
			}

			if !markJobFailed(id) {
				t.Fatalf("could not transition %q job to failed", tt.failWhile)
			}

			job, ok := getJob(id)
			if !ok {
				t.Fatal("failed job was not found")
			}
			if job.Status != StatusFailed {
				t.Errorf("job status = %q, want %q", job.Status, StatusFailed)
			}
		})
	}
}

func TestJobRejectsInvalidStatusTransitions(t *testing.T) {
	tests := []struct {
		name   string
		latest Status
		update func(uuid.UUID) bool
	}{
		{name: "cannot complete pending job", latest: StatusPending, update: markJobCompleted},
		{name: "cannot fail completed job", latest: StatusCompleted, update: markJobFailed},
		{name: "cannot restart failed job", latest: StatusFailed, update: markJobRunning},
		{name: "cannot complete failed job", latest: StatusFailed, update: markJobCompleted},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateJobsTable(t)
			id := createNewJob("https://youtu.be/example")

			switch tt.latest {
			case StatusCompleted:
				if !markJobRunning(id) || !markJobCompleted(id) {
					t.Fatal("could not prepare completed job")
				}
			case StatusFailed:
				if !markJobFailed(id) {
					t.Fatal("could not prepare failed job")
				}
			}

			if tt.update(id) {
				t.Fatal("invalid status transition was accepted")
			}
			job, ok := getJob(id)
			if !ok {
				t.Fatal("job was not found after rejected transition")
			}
			if job.Status != tt.latest {
				t.Errorf("job status = %q, want unchanged status %q", job.Status, tt.latest)
			}
		})
	}
}

func TestSetJobFilepath(t *testing.T) {
	isolateJobsTable(t)

	id := createNewJob("https://youtu.be/example")
	const path = "downloads/example.webm"
	if !setJobFilepath(id, path) {
		t.Fatal("setJobFilepath returned false for an existing job")
	}

	job, ok := getJob(id)
	if !ok {
		t.Fatal("job was not found")
	}
	if job.Filepath != path {
		t.Errorf("job filepath = %q, want %q", job.Filepath, path)
	}
}

func TestSetJobFilepathUnknownID(t *testing.T) {
	isolateJobsTable(t)

	if setJobFilepath(uuid.New(), "downloads/example.webm") {
		t.Fatal("setJobFilepath returned true for an unknown job")
	}
}
