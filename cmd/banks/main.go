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
	Nro       int    `json:"nro"`
	ID        string `json:"id"`
	Nombres   string `json:"nombres"`
	Apellidos string `json:"apellidos"`
	NroCuenta string `json:"nroCuenta"`
	IdBanco   int    `json:"idBanco"`
	Saldo     string `json:"Saldo"`
}

type BancoInfo struct {
	ID           int    `json:"idBanco" bson:"idBanco"`
	Nombre       string `json:"nombreBanco" bson:"nombreBanco"`
	Encriptacion string `json:"encriptacion" bson:"encriptacion"`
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

	mux.HandleFunc("/api/banco", func(w http.ResponseWriter, r *http.Request) {
		info, err := fetchBancoInfo(bankId)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(info)
	})

	port := 9500 + bankId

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
		rows, err := pgDB.Query(fmt.Sprintf("SELECT nro, id, nombres, apellidos, nroCuenta, idBanco, Saldo FROM Cuenta_Banco%d", bankId))
		if err != nil { return nil, err }
		defer rows.Close()
		for rows.Next() {
			var c Cuenta
			if err := rows.Scan(&c.Nro, &c.ID, &c.Nombres, &c.Apellidos, &c.NroCuenta, &c.IdBanco, &c.Saldo); err != nil { return nil, err }
			cuentas = append(cuentas, c)
		}
	case 4, 5, 6: // MySQL
		rows, err := myDB.Query(fmt.Sprintf("SELECT nro, id, nombres, apellidos, nroCuenta, idBanco, Saldo FROM Cuenta_Banco%d", bankId))
		if err != nil { return nil, err }
		defer rows.Close()
		for rows.Next() {
			var c Cuenta
			if err := rows.Scan(&c.Nro, &c.ID, &c.Nombres, &c.Apellidos, &c.NroCuenta, &c.IdBanco, &c.Saldo); err != nil { return nil, err }
			cuentas = append(cuentas, c)
		}
	case 7, 8, 9: // SQL Server
		rows, err := sqlsDB.Query(fmt.Sprintf("SELECT nro, id, nombres, apellidos, nroCuenta, idBanco, Saldo FROM Cuenta_Banco%d", bankId))
		if err != nil { return nil, err }
		defer rows.Close()
		for rows.Next() {
			var c Cuenta
			if err := rows.Scan(&c.Nro, &c.ID, &c.Nombres, &c.Apellidos, &c.NroCuenta, &c.IdBanco, &c.Saldo); err != nil { return nil, err }
			cuentas = append(cuentas, c)
		}
	case 10, 11, 12: // MongoDB
		coll := mdDB.Database("BancosNoSQL").Collection(fmt.Sprintf("Banco%d", bankId))
		cur, err := coll.Find(ctx, bson.M{})
		if err != nil { return nil, err }
		defer cur.Close(ctx)
		for cur.Next(ctx) {
			var c Cuenta
			if err := cur.Decode(&c); err != nil { return nil, err }
			cuentas = append(cuentas, c)
		}
	case 13, 14: // Neo4j
		session := neoDB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
		defer session.Close(ctx)
		res, err := session.Run(ctx, fmt.Sprintf("MATCH (c:Cuenta {idBanco: %d}) RETURN c.nro AS nro, c.id AS id, c.nombres AS nom, c.apellidos AS ape, c.nroCuenta AS nroC, c.idBanco AS idB, c.Saldo AS saldo", bankId), nil)
		if err != nil { return nil, err }
		for res.Next(ctx) {
			rec := res.Record()
			nro, _ := rec.Get("nro")
			id, _ := rec.Get("id")
			nom, _ := rec.Get("nom")
			ape, _ := rec.Get("ape")
			nroC, _ := rec.Get("nroC")
			idB, _ := rec.Get("idB")
			saldo, _ := rec.Get("saldo")
			cuentas = append(cuentas, Cuenta{
				Nro: int(nro.(int64)), ID: fmt.Sprintf("%v", id),
				Nombres: fmt.Sprintf("%v", nom), Apellidos: fmt.Sprintf("%v", ape),
				NroCuenta: fmt.Sprintf("%v", nroC), IdBanco: int(idB.(int64)),
				Saldo: fmt.Sprintf("%v", saldo),
			})
		}

	}
	return cuentas, nil
}

func fetchBancoInfo(bankId int) (*BancoInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var info BancoInfo
	switch bankId {
	case 1, 2, 3: // Postgres
		err := pgDB.QueryRow(fmt.Sprintf("SELECT idBanco, nombreBanco, encriptacion FROM Banco_Banco%d", bankId)).Scan(&info.ID, &info.Nombre, &info.Encriptacion)
		if err != nil { return nil, err }
	case 4, 5, 6: // MySQL
		err := myDB.QueryRow(fmt.Sprintf("SELECT idBanco, nombreBanco, encriptacion FROM Banco_Banco%d", bankId)).Scan(&info.ID, &info.Nombre, &info.Encriptacion)
		if err != nil { return nil, err }
	case 7, 8, 9: // SQL Server
		err := sqlsDB.QueryRow(fmt.Sprintf("SELECT idBanco, nombreBanco, encriptacion FROM Banco_Banco%d", bankId)).Scan(&info.ID, &info.Nombre, &info.Encriptacion)
		if err != nil { return nil, err }
	case 10, 11, 12: // MongoDB
		coll := mdDB.Database("BancosNoSQL").Collection(fmt.Sprintf("BancoInfo%d", bankId))
		err := coll.FindOne(ctx, bson.M{}).Decode(&info)
		if err != nil { return nil, err }
	case 13, 14: // Neo4j
		session := neoDB.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
		defer session.Close(ctx)
		res, err := session.Run(ctx, "MATCH (b:Banco {idBanco: $id}) RETURN b.idBanco AS id, b.nombreBanco AS nombre, b.encriptacion AS enc", map[string]interface{}{"id": bankId})
		if err != nil { return nil, err }

		if res.Next(ctx) {
			rec := res.Record()
			id, _ := rec.Get("id")
			nom, _ := rec.Get("nombre")
			enc, _ := rec.Get("enc")
			info = BancoInfo{ID: int(id.(int64)), Nombre: fmt.Sprintf("%v", nom), Encriptacion: fmt.Sprintf("%v", enc)}
		}
	}
	return &info, nil
}

