package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"asfi-core/internal/database"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Cuenta struct {
	NroCuenta string `json:"NroCuenta"`
	Datos     string `json:"Datos"`
	Saldo     string `json:"Saldo"`
}

// Global connections
var (
	pgDB   *sql.DB
	myDB   *sql.DB
	sqlsDB *sql.DB
	mdDB   *mongo.Client
	neoDB  neo4j.DriverWithContext
)

func main() {
	var err error

	fmt.Println("Conectando bancos a las bases de datos...")
	pgDB, err = database.ConnectPostgres()
	if err != nil { log.Fatal(err) }
	
	myDB, err = database.ConnectMySQL()
	if err != nil { log.Fatal(err) }
	
	sqlsDB, err = database.ConnectSQLServer()
	if err != nil { log.Fatal(err) }
	
	mdDB, err = database.ConnectMongoDB()
	if err != nil { log.Fatal(err) }
	
	neoDB, err = database.ConnectNeo4j()
	if err != nil { log.Fatal(err) }

	fmt.Println("Levantando 14 APIs de Bancos...")
	
	// Start APIs concurrently
	for idx := 1; idx <= 14; idx++ {
		go startBankAPI(idx)
	}

	// Block main thread
	select {}
}

func startBankAPI(bankId int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/cuentas", func(w http.ResponseWriter, r *http.Request) {
		cuentas, err := fetchCuentas(bankId)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cuentas)
	})

	port := 8000 + bankId
	fmt.Printf("Banco %d escuchando en puerto %d...\n", bankId, port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), mux); err != nil {
		log.Fatalf("Error en Banco %d: %v", bankId, err)
	}
}

func fetchCuentas(bankId int) ([]Cuenta, error) {
	var cuentas []Cuenta
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	switch bankId {
	case 1, 2, 3: // Postgres
		rows, err := pgDB.Query(fmt.Sprintf("SELECT NroCuenta, Datos, Saldo FROM Cuentas_Banco%d", bankId))
		if err != nil { return nil, err }
		defer rows.Close()
		for rows.Next() {
			var c Cuenta
			if err := rows.Scan(&c.NroCuenta, &c.Datos, &c.Saldo); err != nil { return nil, err }
			cuentas = append(cuentas, c)
		}
	case 4, 5, 6: // MySQL
		rows, err := myDB.Query(fmt.Sprintf("SELECT NroCuenta, Datos, Saldo FROM Cuentas_Banco%d", bankId))
		if err != nil { return nil, err }
		defer rows.Close()
		for rows.Next() {
			var c Cuenta
			if err := rows.Scan(&c.NroCuenta, &c.Datos, &c.Saldo); err != nil { return nil, err }
			cuentas = append(cuentas, c)
		}
	case 7, 8, 9: // SQL Server
		rows, err := sqlsDB.Query(fmt.Sprintf("SELECT NroCuenta, Datos, Saldo FROM Cuentas_Banco%d", bankId))
		if err != nil { return nil, err }
		defer rows.Close()
		for rows.Next() {
			var c Cuenta
			if err := rows.Scan(&c.NroCuenta, &c.Datos, &c.Saldo); err != nil { return nil, err }
			cuentas = append(cuentas, c)
		}
	case 10, 11, 12: // MongoDB
		coll := mdDB.Database("BancosNoSQL").Collection(fmt.Sprintf("Banco%d", bankId))
		cur, err := coll.Find(ctx, bson.M{})
		if err != nil { return nil, err }
		defer cur.Close(ctx)
		for cur.Next(ctx) {
			var raw map[string]interface{}
			if err := cur.Decode(&raw); err != nil { return nil, err }
			c := Cuenta{
				NroCuenta: fmt.Sprintf("%v", raw["_id"]),
				Datos:     fmt.Sprintf("%v", raw["Datos"]),
				Saldo:     fmt.Sprintf("%v", raw["Saldo"]),
			}
			cuentas = append(cuentas, c)
		}
	case 13, 14: // Neo4j
		session := neoDB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
		defer session.Close(ctx)
		res, err := session.Run(ctx, fmt.Sprintf("MATCH (c:Cuenta {Banco: %d}) RETURN c.NroCuenta AS nro, c.Datos AS datos, c.Saldo AS saldo", bankId), nil)
		if err != nil { return nil, err }
		for res.Next(ctx) {
			rec := res.Record()
			nro, _ := rec.Get("nro")
			datos, _ := rec.Get("datos")
			saldo, _ := rec.Get("saldo")
			cuentas = append(cuentas, Cuenta{
				NroCuenta: fmt.Sprintf("%v", nro),
				Datos:     fmt.Sprintf("%v", datos),
				Saldo:     fmt.Sprintf("%v", saldo),
			})
		}
	}
	return cuentas, nil
}
