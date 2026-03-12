package main

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func initDB() {
    user := os.Getenv("db_user")
    pass := os.Getenv("db_password")
    host := os.Getenv("db_host")
    dbname := os.Getenv("db")
    dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s", user, pass, host, dbname)
    var err error
    db, err = sql.Open("mysql", dsn)
    if err != nil {
        panic(err)
    }
    if err := db.Ping(); err != nil {
        panic(err)
    }
}

func getTopic(c *gin.Context) {
	model := os.Getenv("model")
	url := "http://localhost:11434/api/generate"

    payload := map[string]string{
        "model":  model,
        "prompt": "Write a random topic for an essay. I want as a response only the topic for example: The Impact of Social Media on the Decline of Face-to-Face Communication: A Critical Examination. The response has to be raw so don't write Here is a topic...",
    }

    buf := new(bytes.Buffer)
    json.NewEncoder(buf).Encode(payload)

    resp, err := http.Post(url, "application/json", buf)
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()
	var topic string
    scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan(){
		line := scanner.Bytes()

		if len(line) == 0{
			continue
		}

		var chunk OllamaChunk
		if err := json.Unmarshal(line,&chunk); err != nil{
			fmt.Println("JSON parse error:", err)
			continue
		}
		topic += chunk.Response
		if chunk.Done{
			break
		}
	}

	if err := scanner.Err(); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

    c.JSON(200, gin.H{"topic": topic})
}

func submitResponse(c *gin.Context) {
    var req SubmitRequest
    if err := c.BindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }

    model := os.Getenv("model")
    url := "http://localhost:11434/api/generate"
    prompt := fmt.Sprintf("Given the topic: %s write in JSON format the corrections at the given word index in the given text and an integer mark from 0 to 100. Only return the JSON with corrections. %s", req.Topic, req.Response)

    payload := map[string]string{
        "model":  model,
        "prompt": prompt,
    }

    buf := new(bytes.Buffer)
    json.NewEncoder(buf).Encode(payload)

    resp, err := http.Post(url, "application/json", buf)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
    	return
    }
    defer resp.Body.Close()

    c.Writer.Header().Set("Content-Type", "application/json")

    scanner := bufio.NewScanner(resp.Body)
    for scanner.Scan() {
        line := scanner.Bytes()
        if len(line) == 0 {
            continue
        }
        c.Writer.Write(line)
    }

    c.Writer.Flush()
}
func getTest(c *gin.Context) {
    testId := c.Param("id")
    idInt, err := strconv.Atoi(testId)
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid test ID"})
        return
    }

    if err := db.Ping(); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
    }

    query := "SELECT id_test, topic, response, mark, started_in, finished_in FROM test WHERE id_test = ?"
    stmt, err := db.Prepare(query)
    if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
    defer stmt.Close()

    res := Test{}
    row := stmt.QueryRow(idInt)
    err = row.Scan(&res.ID, &res.Topic, &res.Response, &res.Mark, &res.StartedIn, &res.FinishedIn)
    if err != nil {
        if err == sql.ErrNoRows {
            c.JSON(404, gin.H{"error": "Test not found"})
            return
        }
		c.JSON(500, gin.H{"error": err.Error()})
    	return
    }

    corrQuery := "SELECT id_correction, content, correction_index FROM correction WHERE fk_test = ?"
    corrRows, err := db.Query(corrQuery, idInt)
    if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
    	return
    }
    defer corrRows.Close()

    for corrRows.Next() {
        var corr Correction
        if err := corrRows.Scan(&corr.ID, &corr.Text, &corr.Index); err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
    		return
        }
        res.Corrections = append(res.Corrections, corr)
    }

    c.JSON(200, res)
}

func addTest(c *gin.Context) {
    var req AddTestRequest
    if err := c.BindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request body"})
        return
    }

    if err := db.Ping(); err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
    	return
    }

    query := "INSERT INTO test (topic, response, mark, finished_in) VALUES (?, ?, ?, ?)"
    stmt, err := db.Prepare(query)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
    	return
    }
    defer stmt.Close()

    res, err := stmt.Exec(req.Topic, req.Response, req.Mark, req.FinishedIn)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
    	return
    }

    testID, _ := res.LastInsertId()

    corrStmt, err := db.Prepare("INSERT INTO correction (fk_test, content, indexOfCorrection) VALUES (?, ?, ?)")
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
    	return
    }
    defer corrStmt.Close()

    for i, corr := range req.Corrections {
        _, err := corrStmt.Exec(testID, corr.Text, i)
        if err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
    		return
        }
    }

    c.JSON(200, gin.H{"success": true, "test_id": testID})
}


func apiRun(address string){
	initDB()
    defer db.Close()

	router := gin.Default()
	router.GET("/getTopic", getTopic)
	router.POST("/submitResponse", submitResponse)
	router.POST("/addTest", addTest)
	router.GET("/getTest/:id", getTest)

    router.Run(address)
}