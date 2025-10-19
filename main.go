package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// Simple in-memory storage for upload sessions
var uploadSessions = make(map[string]*UploadSession)

type UploadSession struct {
	UUID       string
	Repository string
	StartedAt  time.Time
	Data       []byte
	LastAccess time.Time
}

type Manifest struct {
	SchemaVersion int    `json:"schemaVersion"`
	MediaType     string `json:"mediaType"`
	Config        struct {
		MediaType string `json:"mediaType"`
		Size      int64  `json:"size"`
		Digest    string `json:"digest"`
	} `json:"config"`
	Layers []struct {
		MediaType string `json:"mediaType"`
		Size      int64  `json:"size"`
		Digest    string `json:"digest"`
	} `json:"layers"`
}

func main() {
	// Create storage directories
	os.MkdirAll("./storage/blobs", 0755)
	os.MkdirAll("./storage/manifests", 0755)

	// Clean up old upload sessions every 10 minutes
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			cleanupOldSessions()
		}
	}()

	router := mux.NewRouter()

	// Docker Registry HTTP API V2 routes
	router.HandleFunc("/v2/", handleRegistryPing).Methods("GET")

	// Manifest operations
	router.HandleFunc("/v2/{name:.*}/manifests/{reference}", handleGetManifest).Methods("GET")
	router.HandleFunc("/v2/{name:.*}/manifests/{reference}", handlePutManifest).Methods("PUT")

	// Blob operations
	router.HandleFunc("/v2/{name:.*}/blobs/{digest}", handleGetBlob).Methods("GET")
	router.HandleFunc("/v2/{name:.*}/blobs/{digest}", handleHeadBlob).Methods("HEAD")

	// Upload operations
	router.HandleFunc("/v2/{name:.*}/blobs/uploads/", handleStartUpload).Methods("POST")
	router.HandleFunc("/v2/{name:.*}/blobs/uploads/{uuid}", handleUploadChunk).Methods("PATCH")
	router.HandleFunc("/v2/{name:.*}/blobs/uploads/{uuid}", handleCompleteUpload).Methods("PUT")
	router.HandleFunc("/v2/{name:.*}/blobs/uploads/{uuid}", handleGetUploadStatus).Methods("GET")

	log.Println("Starting container registry on :5000")
	log.Fatal(http.ListenAndServe(":5000", router))
}

func cleanupOldSessions() {
	cutoff := time.Now().Add(-30 * time.Minute) // Clean sessions older than 30 minutes
	for uuid, session := range uploadSessions {
		if session.LastAccess.Before(cutoff) {
			log.Printf("Cleaning up old upload session: %s", uuid)
			delete(uploadSessions, uuid)
		}
	}
}

func getBaseURL(r *http.Request) string {
	// Check for forwarded protocol and host (for proxies/tunnels)
	scheme := "http"
	if r.Header.Get("X-Forwarded-Proto") != "" {
		scheme = r.Header.Get("X-Forwarded-Proto")
	} else if r.TLS != nil {
		scheme = "https"
	}

	host := r.Host
	if r.Header.Get("X-Forwarded-Host") != "" {
		host = r.Header.Get("X-Forwarded-Host")
	}

	return fmt.Sprintf("%s://%s", scheme, host)
}

func handleRegistryPing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Docker-Distribution-API-Version", "registry/2.0")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("{}"))
}

func handleGetManifest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]
	reference := vars["reference"]

	log.Printf("GET manifest: %s:%s", name, reference)

	// Create safe filename
	filename := strings.ReplaceAll(name, "/", "_") + "_" + reference + ".json"
	manifestPath := filepath.Join("./storage/manifests", filename)

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		log.Printf("Manifest not found: %s", manifestPath)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Calculate digest for the manifest
	hash := sha256.Sum256(data)
	digest := fmt.Sprintf("sha256:%x", hash)

	w.Header().Set("Content-Type", "application/vnd.docker.distribution.manifest.v2+json")
	w.Header().Set("Docker-Content-Digest", digest)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func handlePutManifest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]
	reference := vars["reference"]

	log.Printf("PUT manifest: %s:%s", name, reference)

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Validate JSON
	var manifest Manifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		log.Printf("Invalid manifest JSON: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Create safe filename
	filename := strings.ReplaceAll(name, "/", "_") + "_" + reference + ".json"
	manifestPath := filepath.Join("./storage/manifests", filename)

	err = os.WriteFile(manifestPath, body, 0644)
	if err != nil {
		log.Printf("Error saving manifest: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Calculate digest
	hash := sha256.Sum256(body)
	digest := fmt.Sprintf("sha256:%x", hash)

	w.Header().Set("Docker-Content-Digest", digest)
	w.Header().Set("Location", fmt.Sprintf("/v2/%s/manifests/%s", name, digest))
	w.WriteHeader(http.StatusCreated)
}

func handleGetBlob(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	digest := vars["digest"]

	log.Printf("GET blob: %s", digest)

	// Replace colon with underscore for Windows compatibility
	safeDigest := strings.ReplaceAll(digest, ":", "_")
	blobPath := filepath.Join("./storage/blobs", safeDigest)

	file, err := os.Open(blobPath)
	if err != nil {
		log.Printf("Blob not found: %s", blobPath)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Docker-Content-Digest", digest)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", stat.Size()))
	w.WriteHeader(http.StatusOK)

	io.Copy(w, file)
}

func handleHeadBlob(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	digest := vars["digest"]

	log.Printf("HEAD blob: %s", digest)

	// Replace colon with underscore for Windows compatibility
	safeDigest := strings.ReplaceAll(digest, ":", "_")
	blobPath := filepath.Join("./storage/blobs", safeDigest)

	stat, err := os.Stat(blobPath)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Docker-Content-Digest", digest)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", stat.Size()))
	w.WriteHeader(http.StatusOK)
}

func handleStartUpload(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	log.Printf("POST start upload for: %s", name)

	// Generate UUID for upload session
	uuid := fmt.Sprintf("%d", time.Now().UnixNano())

	session := &UploadSession{
		UUID:       uuid,
		Repository: name,
		StartedAt:  time.Now(),
		LastAccess: time.Now(),
		Data:       make([]byte, 0),
	}

	uploadSessions[uuid] = session

	// Get the proper base URL for Location header
	baseURL := getBaseURL(r)
	location := fmt.Sprintf("%s/v2/%s/blobs/uploads/%s", baseURL, name, uuid)

	w.Header().Set("Location", location)
	w.Header().Set("Range", "0-0")
	w.Header().Set("Docker-Upload-UUID", uuid)
	w.WriteHeader(http.StatusAccepted)

	log.Printf("Started upload session %s for %s, Location: %s", uuid, name, location)
}

func handleUploadChunk(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	uuid := vars["uuid"]
	name := vars["name"]

	log.Printf("PATCH upload chunk for: %s, uuid: %s", name, uuid)

	session, exists := uploadSessions[uuid]
	if !exists {
		log.Printf("Upload session not found: %s", uuid)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Update last access time
	session.LastAccess = time.Now()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading upload chunk: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	session.Data = append(session.Data, body...)

	// Get the proper base URL for Location header
	baseURL := getBaseURL(r)
	location := fmt.Sprintf("%s/v2/%s/blobs/uploads/%s", baseURL, name, uuid)

	w.Header().Set("Location", location)
	w.Header().Set("Range", fmt.Sprintf("0-%d", len(session.Data)-1))
	w.Header().Set("Docker-Upload-UUID", uuid)
	w.WriteHeader(http.StatusAccepted)

	log.Printf("Upload chunk processed for %s, total size: %d bytes", uuid, len(session.Data))
}

func handleCompleteUpload(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	uuid := vars["uuid"]
	name := vars["name"]
	digest := r.URL.Query().Get("digest")

	log.Printf("PUT complete upload for: %s, uuid: %s, digest: %s", name, uuid, digest)

	session, exists := uploadSessions[uuid]
	if !exists {
		log.Printf("Upload session not found during completion: %s", uuid)
		log.Printf("Available sessions: %v", getSessionUUIDs())
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Update last access time
	session.LastAccess = time.Now()

	// Read any remaining data
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading final upload data: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	session.Data = append(session.Data, body...)

	// Verify digest
	hash := sha256.Sum256(session.Data)
	calculatedDigest := fmt.Sprintf("sha256:%x", hash)

	if digest != "" && digest != calculatedDigest {
		log.Printf("Digest mismatch: expected %s, got %s", digest, calculatedDigest)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Save blob
	// Replace colon with underscore for Windows compatibility
	safeDigest := strings.ReplaceAll(calculatedDigest, ":", "_")
	blobPath := filepath.Join("./storage/blobs", safeDigest)
	err = os.WriteFile(blobPath, session.Data, 0644)
	if err != nil {
		log.Printf("Error saving blob: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Clean up session
	delete(uploadSessions, uuid)

	// Get the proper base URL for Location header
	baseURL := getBaseURL(r)
	location := fmt.Sprintf("%s/v2/%s/blobs/%s", baseURL, name, calculatedDigest)

	w.Header().Set("Location", location)
	w.Header().Set("Docker-Content-Digest", calculatedDigest)
	w.WriteHeader(http.StatusCreated)

	log.Printf("Upload completed successfully for %s, digest: %s, size: %d bytes", name, calculatedDigest, len(session.Data))
}

func getSessionUUIDs() []string {
	var uuids []string
	for uuid := range uploadSessions {
		uuids = append(uuids, uuid)
	}
	return uuids
}

func handleGetUploadStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	uuid := vars["uuid"]
	name := vars["name"]

	log.Printf("GET upload status for: %s, uuid: %s", name, uuid)

	session, exists := uploadSessions[uuid]
	if !exists {
		log.Printf("Upload session not found: %s", uuid)
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Update last access time
	session.LastAccess = time.Now()

	// Get the proper base URL for Location header
	baseURL := getBaseURL(r)
	location := fmt.Sprintf("%s/v2/%s/blobs/uploads/%s", baseURL, name, uuid)

	w.Header().Set("Location", location)
	w.Header().Set("Range", fmt.Sprintf("0-%d", len(session.Data)-1))
	w.Header().Set("Docker-Upload-UUID", uuid)
	w.WriteHeader(http.StatusNoContent)

	log.Printf("Upload status returned for %s, current size: %d bytes", uuid, len(session.Data))
}
