package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func setupTestDB() (*sql.DB, error) {
	connStr := "host=localhost port=5432 user=postgres password=password dbname=employees_test sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec("DROP TABLE IF EXISTS employees")
	if err != nil {
		return nil, err
	}

	err = initDB(db)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func TestCreateEmployee(t *testing.T) {
	if os.Getenv("SKIP_DB_TESTS") == "true" {
		t.Skip("Skipping database tests")
	}

	db, err := setupTestDB()
	if err != nil {
		t.Skip("Could not connect to test database:", err)
	}
	defer db.Close()

	server := NewServer(db)
	router := mux.NewRouter()
	router.HandleFunc("/employees", server.createEmployee).Methods("POST")

	tests := []struct {
		name         string
		payload      Employee
		expectedCode int
	}{
		{
			name: "Valid employee",
			payload: Employee{
				Name:  "Габит Габитович",
				Phone: "+7 777 777 77 01",
				City:  "Алматы",
			},
			expectedCode: http.StatusCreated,
		},
		{
			name: "Missing name",
			payload: Employee{
				Phone: "+7 777 777 77 01",
				City:  "Алматы",
			},
			expectedCode: http.StatusBadRequest,
		},
		{
			name: "Missing phone",
			payload: Employee{
				Name: "Габит Габитович",
				City: "Алматы",
			},
			expectedCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonData, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/employees", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.expectedCode {
				t.Errorf("handler returned wrong status code: got %v want %v",
					status, tt.expectedCode)
			}

			if tt.expectedCode == http.StatusCreated {
				var employee Employee
				err := json.Unmarshal(rr.Body.Bytes(), &employee)
				if err != nil {
					t.Errorf("Could not unmarshal response: %v", err)
				}
				if employee.ID == 0 {
					t.Errorf("Expected employee ID to be set")
				}
			}
		})
	}
}

func TestGetEmployees(t *testing.T) {
	if os.Getenv("SKIP_DB_TESTS") == "true" {
		t.Skip("Skipping database tests")
	}

	db, err := setupTestDB()
	if err != nil {
		t.Skip("Could not connect to test database:", err)
	}
	defer db.Close()

	_, err = db.Exec("INSERT INTO employees (name, phone, city) VALUES ($1, $2, $3)",
		"Габит Габитович", "+7 777 777 77 01", "Алматы")
	if err != nil {
		t.Fatalf("Could not insert test data: %v", err)
	}

	server := NewServer(db)
	router := mux.NewRouter()
	router.HandleFunc("/employees", server.getEmployees).Methods("GET")

	req, _ := http.NewRequest("GET", "/employees", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var employees []Employee
	err = json.Unmarshal(rr.Body.Bytes(), &employees)
	if err != nil {
		t.Errorf("Could not unmarshal response: %v", err)
	}

	if len(employees) == 0 {
		t.Errorf("Expected at least one employee")
	}

	if employees[0].Name != "Габит Габитович" {
		t.Errorf("Expected first employee name to be 'Габит Габитович', got '%s'", employees[0].Name)
	}
}

func TestGetEmployeeByID(t *testing.T) {
	if os.Getenv("SKIP_DB_TESTS") == "true" {
		t.Skip("Skipping database tests")
	}

	db, err := setupTestDB()
	if err != nil {
		t.Skip("Could not connect to test database:", err)
	}
	defer db.Close()

	var id int
	err = db.QueryRow("INSERT INTO employees (name, phone, city) VALUES ($1, $2, $3) RETURNING id",
		"Арман Канатович", "+7 747 555 33 11", "Шымкент").Scan(&id)
	if err != nil {
		t.Fatalf("Could not insert test data: %v", err)
	}

	server := NewServer(db)
	router := mux.NewRouter()
	router.HandleFunc("/employees/{id}", server.getEmployeeByID).Methods("GET")

	req, _ := http.NewRequest("GET", fmt.Sprintf("/employees/%d", id), nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var employee Employee
	err = json.Unmarshal(rr.Body.Bytes(), &employee)
	if err != nil {
		t.Errorf("Could not unmarshal response: %v", err)
	}

	if employee.Name != "Арман Канатович" {
		t.Errorf("Expected employee name to be 'Арман Канатович', got '%s'", employee.Name)
	}

	req, _ = http.NewRequest("GET", "/employees/999999", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code for non-existent employee: got %v want %v",
			status, http.StatusNotFound)
	}
}

func TestHealthCheck(t *testing.T) {
	server := NewServer(nil)
	router := mux.NewRouter()
	router.HandleFunc("/health", server.healthCheck).Methods("GET")

	req, _ := http.NewRequest("GET", "/health", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	expected := "OK"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}
