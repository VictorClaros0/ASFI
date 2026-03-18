package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"asfi-core/internal/database"
	"asfi-core/pkg/crypto"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Record struct {
	Nro            int
	Identificacion string
	Nombres        string
	Apellidos      string
	NroCuenta      string
	IdBanco        int
	Saldo          string
}

// Global encryptors
var (
	caesar    = crypto.NewCaesar(5)
	atbash    = crypto.NewAtbash()
	vigenere  = crypto.NewVigenere("ASFI2026")
	playfair  = crypto.NewPlayfair([]byte("BOLIVIA"))
	hill, _   = crypto.NewHill(3, 3, 2, 5) // Determinant 9 (valid inv mod 256)
	desCip    = crypto.NewDES("BANKKEYS")
	des3Cip   = crypto.NewTripleDES("BANKKEYS_TRIPLE_DES_1234")
	blowCip   = crypto.NewBlowfish("BLOWFISH_KEY_123")
	twoCip    = crypto.NewTwofish("TWOFISH_KEY_123_45")
	aesCip    = crypto.NewAES("AES_KEY_BANK_123456789")
	rsaCip, _ = crypto.NewRSA()
	elgCip, _ = crypto.NewElGamal()
	eccCip, _ = crypto.NewECC()
	chaCip    = crypto.NewChaCha20("CHACHA20_KEY_1234567890123456789")
)

func getEncryptor(bankId int) crypto.Encryptor {
	switch bankId {
	case 1:
		return caesar
	case 2:
		return atbash
	case 3:
		return vigenere
	case 4:
		return playfair
	case 5:
		return hill
	case 6:
		return desCip
	case 7:
		return des3Cip
	case 8:
		return blowCip
	case 9:
		return twoCip
	case 10:
		return aesCip
	case 11:
		return rsaCip
	case 12:
		return elgCip
	case 13:
		return eccCip
	case 14:
		return chaCip
	default:
		return aesCip
	}
}

func main() {
	fmt.Println("Conectando a bases de datos...")
	pg, err := database.ConnectPostgres()
	if err != nil {
		log.Fatal(err)
	}
	defer pg.Close()

	my, err := database.ConnectMySQL()
	if err != nil {
		log.Fatal(err)
	}
	defer my.Close()

	sqls, err := database.ConnectSQLServer()
	if err != nil {
		log.Fatal(err)
	}
	defer sqls.Close()

	md, err := database.ConnectMongoDB()
	if err != nil {
		log.Fatal(err)
	}
	defer md.Disconnect(context.TODO())

	neo, err := database.ConnectNeo4j()
	if err != nil {
		log.Fatal(err)
	}
	defer neo.Close(context.TODO())

	// Guardar claves asimétricas al disco para que ASFI las pueda cargar
	fmt.Println("Guardando claves asimétricas en disco (crypto_keys.json)...")
	if err := crypto.SaveKeys(rsaCip, eccCip, elgCip); err != nil {
		log.Fatalf("Error guardando claves: %v", err)
	}
	fmt.Println("✔ Claves guardadas.")

	fmt.Println("Creando tablas iniciales en SQL y limpiando NoSQL...")
	for i := 1; i <= 3; i++ {
		_, _ = pg.Exec(fmt.Sprintf("DROP TABLE IF EXISTS Cuentas_Banco%d", i))
		_, _ = pg.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS Cuentas_Banco%d (NroCuenta VARCHAR(50) PRIMARY KEY, Datos TEXT, Saldo TEXT)", i))
	}
	for i := 4; i <= 6; i++ {
		_, _ = my.Exec(fmt.Sprintf("DROP TABLE IF EXISTS Cuentas_Banco%d", i))
		_, _ = my.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS Cuentas_Banco%d (NroCuenta VARCHAR(50) PRIMARY KEY, Datos TEXT, Saldo TEXT)", i))
	}
	for i := 7; i <= 9; i++ {
		_, _ = sqls.Exec(fmt.Sprintf("IF EXISTS (SELECT * FROM sysobjects WHERE name='Cuentas_Banco%d' and xtype='U') DROP TABLE Cuentas_Banco%d", i, i))
		_, _ = sqls.Exec(fmt.Sprintf("CREATE TABLE Cuentas_Banco%d (NroCuenta VARCHAR(50) PRIMARY KEY, Datos TEXT, Saldo TEXT)", i))
	}

	// Limpiar MongoDB y Neo4j
	for i := 10; i <= 12; i++ {
		_ = md.Database("BancosNoSQL").Collection(fmt.Sprintf("Banco%d", i)).Drop(context.TODO())
	}
	session := neo.NewSession(context.TODO(), neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	_, _ = session.Run(context.TODO(), "MATCH (n:Cuenta) DETACH DELETE n", nil)
	session.Close(context.TODO())

	fmt.Println("Parseando CSV completo (12 millones de registros aprox)...")
	file, err := os.Open("C:/Users/hugho/Desktop/bddsDistri/01 - Practica 2 Dataset.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// Skip header
	_, _ = reader.Read()

	start := time.Now()
	// Crear canales dinámicos para los 14 bancos
	chs := make([]chan Record, 15)
	var wg sync.WaitGroup

	// Usaremos 4 workers en paralelo puro por Banco (56 hilos simultáneos al 100% CPU)
	for i := 1; i <= 14; i++ {
		chs[i] = make(chan Record, 5000)
		for w := 0; w < 4; w++ {
			wg.Add(1)
			go processBatches(i, chs[i], pg, my, sqls, md, neo, &wg)
		}
	}

	count := 0
	for {
		record, err := reader.Read()
		if err != nil {
			break
		}

		nro, _ := strconv.Atoi(record[0])
		idBanco, _ := strconv.Atoi(record[5])
		r := Record{
			Nro: nro, Identificacion: record[1], Nombres: record[2],
			Apellidos: record[3], NroCuenta: record[4], IdBanco: idBanco, Saldo: record[6],
		}

		chs[idBanco] <- r
		count++
		if count%50000 == 0 {
			fmt.Printf("Procesados %d registros...\n", count)
		}
	}

	// Cerrar canales para que los workers finalicen
	for i := 1; i <= 14; i++ {
		close(chs[i])
	}

	wg.Wait()
	elapsed := time.Since(start)
	
	fmt.Printf("\n🚀 ¡DESLIMITADO Y COMPLETADO AL 100%% DE POTENCIA!\n")
	fmt.Printf("Población completada en %s. Se procesaron e insertaron masivamente %d registros.\n", elapsed, count)
}

func processBatches(bankId int, ch <-chan Record, pg, my, sqls *sql.DB, md *mongo.Client, neo neo4j.DriverWithContext, wg *sync.WaitGroup) {
	defer wg.Done()
	enc := getEncryptor(bankId)
	
	var batch []Record

	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		switch bankId {
		case 1, 2, 3: // Postgres BULK INSERT
			query := fmt.Sprintf("INSERT INTO Cuentas_Banco%d (NroCuenta, Datos, Saldo) VALUES ", bankId)
			var vals []interface{}
			for i, r := range batch {
				d, _ := enc.Encrypt(fmt.Sprintf("%s|%s|%s", r.Identificacion, r.Nombres, r.Apellidos))
				s, _ := enc.Encrypt(r.Saldo)
				query += fmt.Sprintf("($%d, $%d, $%d),", i*3+1, i*3+2, i*3+3)
				vals = append(vals, r.NroCuenta, d, s)
			}
			query = query[:len(query)-1] + " ON CONFLICT DO NOTHING"
			_, _ = pg.Exec(query, vals...)

		case 4, 5, 6: // MySQL BULK INSERT
			query := fmt.Sprintf("INSERT IGNORE INTO Cuentas_Banco%d (NroCuenta, Datos, Saldo) VALUES ", bankId)
			var vals []interface{}
			for _, r := range batch {
				d, _ := enc.Encrypt(fmt.Sprintf("%s|%s|%s", r.Identificacion, r.Nombres, r.Apellidos))
				s, _ := enc.Encrypt(r.Saldo)
				query += "(?, ?, ?),"
				vals = append(vals, r.NroCuenta, d, s)
			}
			query = query[:len(query)-1]
			_, _ = my.Exec(query, vals...)

		case 7, 8, 9: // SQL Server BULK INSERT (Límites de params 2100 max)
			query := fmt.Sprintf("INSERT INTO Cuentas_Banco%d (NroCuenta, Datos, Saldo) VALUES ", bankId)
			var vals []interface{}
			c := 1
			for _, r := range batch {
				d, _ := enc.Encrypt(fmt.Sprintf("%s|%s|%s", r.Identificacion, r.Nombres, r.Apellidos))
				s, _ := enc.Encrypt(r.Saldo)
				query += fmt.Sprintf("(@p%d, @p%d, @p%d),", c, c+1, c+2)
				vals = append(vals, r.NroCuenta, d, s)
				c += 3
			}
			query = query[:len(query)-1]
			_, _ = sqls.Exec(query, vals...)

		case 10, 11, 12: // MongoDB BULK INSERT
			coll := md.Database("BancosNoSQL").Collection(fmt.Sprintf("Banco%d", bankId))
			var docs []interface{}
			for _, r := range batch {
				d, _ := enc.Encrypt(fmt.Sprintf("%s|%s|%s", r.Identificacion, r.Nombres, r.Apellidos))
				s, _ := enc.Encrypt(r.Saldo)
				docs = append(docs, bson.M{"_id": r.NroCuenta, "Datos": d, "Saldo": s})
			}
			_, _ = coll.InsertMany(ctx, docs)

		case 13, 14: // Neo4j BULK UNWIND
			session := neo.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
			defer session.Close(ctx)
			var data []map[string]interface{}
			for _, r := range batch {
				d, _ := enc.Encrypt(fmt.Sprintf("%s|%s|%s", r.Identificacion, r.Nombres, r.Apellidos))
				s, _ := enc.Encrypt(r.Saldo)
				data = append(data, map[string]interface{}{"nro": r.NroCuenta, "datos": d, "saldo": s})
			}
			query := fmt.Sprintf("UNWIND $batch AS row MERGE (c:Cuenta {NroCuenta: row.nro}) SET c.Datos = row.datos, c.Saldo = row.saldo, c.Banco = %d", bankId)
			_, _ = session.Run(ctx, query, map[string]interface{}{"batch": data})
		}
		batch = nil // Reset
	}

	for r := range ch {
		batch = append(batch, r)
		// Procesamos en bloques de 300 para no reventar límites de red/parámetros, pero masivos al fin.
		if len(batch) >= 300 {
			flush()
		}
	}
	flush() // Terminar remanentes
}
