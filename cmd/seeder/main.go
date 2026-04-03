package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"

	"asfi-core/internal/database"
	"asfi-core/pkg/crypto"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Record struct {
	Nro            int
	Identificacion string
	Nombres        string
	Apellidos      string
	NroCuenta      string
	IdBanco        int
	Saldo          string
	// Encrypted fields for pipeline
	IdEnc  string
	NomEnc string
	ApeEnc string
	SalEnc string
}

type BankMetadata struct {
	ID           int
	Nombre       string
	Encriptacion string
}

var banksInfo = map[int]BankMetadata{
	1:  {1, "Banco Unión S.A.", "Cifrado César"},
	2:  {2, "Banco Mercantil Santa Cruz S.A.", "Cifrado Atbash"},
	3:  {3, "Banco Nacional de Bolivia S.A. (BNB)", "Cifrado Vigenère"},
	4:  {4, "Banco de Crédito de Bolivia S.A. (BCP)", "Cifrado Playfair"},
	5:  {5, "Banco BISA S.A.", "Cifrado Hill"},
	6:  {6, "Banco Ganadero S.A.", "DES"},
	7:  {7, "Banco Económico S.A.", "3DES"},
	8:  {8, "Banco Prodem S.A.", "Blowfish"},
	9:  {9, "Banco Solidario S.A.", "Twofish"},
	10: {10, "Banco Fortaleza S.A.", "AES"},
	11: {11, "Banco FIE S.A.", "RSA"},
	12: {12, "Banco PYME de la Comunidad S.A.", "ElGamal"},
	13: {13, "Banco de Desarrollo Productivo S.A.M.", "ECC"},
	14: {14, "Banco de la Nación Argentina", "ChaCha20"},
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
	// Pooling: para que la concurrencia de escrituras sea efectiva
	pg.SetMaxOpenConns(50)
	pg.SetMaxIdleConns(25)
	pg.SetConnMaxLifetime(5 * time.Minute)
	defer pg.Close()

	my, err := database.ConnectMySQL()
	if err != nil {
		log.Fatal(err)
	}
	my.SetMaxOpenConns(50)
	my.SetMaxIdleConns(25)
	my.SetConnMaxLifetime(5 * time.Minute)
	defer my.Close()

	sqls, err := database.ConnectSQLServer()
	if err != nil {
		log.Fatal(err)
	}
	sqls.SetMaxOpenConns(50)
	sqls.SetMaxIdleConns(25)
	sqls.SetConnMaxLifetime(5 * time.Minute)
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
	fmt.Println("Claves guardadas.")

	fmt.Println("Creando tablas iniciales en SQL y limpiando NoSQL...")
	for i := 1; i <= 3; i++ {
		_, _ = pg.Exec(fmt.Sprintf("DROP TABLE IF EXISTS Cuenta_Banco%d", i))
		_, _ = pg.Exec(fmt.Sprintf("DROP TABLE IF EXISTS Banco_Banco%d", i))
		_, _ = pg.Exec(fmt.Sprintf("CREATE TABLE Banco_Banco%d (idBanco INT PRIMARY KEY, nombreBanco VARCHAR(100), encriptacion VARCHAR(100))", i))
		_, _ = pg.Exec(fmt.Sprintf("CREATE TABLE Cuenta_Banco%d (nro INT, id TEXT, nombres TEXT, apellidos TEXT, nroCuenta VARCHAR(50) PRIMARY KEY, idBanco INT, Saldo TEXT)", i))
		info := banksInfo[i]
		_, _ = pg.Exec(fmt.Sprintf("INSERT INTO Banco_Banco%d (idBanco, nombreBanco, encriptacion) VALUES ($1, $2, $3)", i), info.ID, info.Nombre, info.Encriptacion)
	}
	for i := 4; i <= 6; i++ {
		_, _ = my.Exec(fmt.Sprintf("DROP TABLE IF EXISTS Cuenta_Banco%d", i))
		_, _ = my.Exec(fmt.Sprintf("DROP TABLE IF EXISTS Banco_Banco%d", i))
		_, _ = my.Exec(fmt.Sprintf("CREATE TABLE Banco_Banco%d (idBanco INT PRIMARY KEY, nombreBanco VARCHAR(100), encriptacion VARCHAR(100))", i))
		_, _ = my.Exec(fmt.Sprintf("CREATE TABLE Cuenta_Banco%d (nro INT, id TEXT, nombres TEXT, apellidos TEXT, nroCuenta VARCHAR(50) PRIMARY KEY, idBanco INT, Saldo TEXT)", i))
		info := banksInfo[i]
		_, _ = my.Exec(fmt.Sprintf("INSERT INTO Banco_Banco%d (idBanco, nombreBanco, encriptacion) VALUES (?, ?, ?)", i), info.ID, info.Nombre, info.Encriptacion)
	}
	for i := 7; i <= 9; i++ {
		_, _ = sqls.Exec(fmt.Sprintf("IF EXISTS (SELECT * FROM sysobjects WHERE name='Cuenta_Banco%d' and xtype='U') DROP TABLE Cuenta_Banco%d", i, i))
		_, _ = sqls.Exec(fmt.Sprintf("IF EXISTS (SELECT * FROM sysobjects WHERE name='Banco_Banco%d' and xtype='U') DROP TABLE Banco_Banco%d", i, i))
		_, _ = sqls.Exec(fmt.Sprintf("CREATE TABLE Banco_Banco%d (idBanco INT PRIMARY KEY, nombreBanco VARCHAR(100), encriptacion VARCHAR(100))", i))
		_, _ = sqls.Exec(fmt.Sprintf("CREATE TABLE Cuenta_Banco%d (nro INT, id TEXT, nombres TEXT, apellidos TEXT, nroCuenta VARCHAR(50) PRIMARY KEY, idBanco INT, Saldo TEXT)", i))
		info := banksInfo[i]
		_, _ = sqls.Exec(fmt.Sprintf("INSERT INTO Banco_Banco%d (idBanco, nombreBanco, encriptacion) VALUES (@p1, @p2, @p3)", i), info.ID, info.Nombre, info.Encriptacion)
	}

	// Limpiar MongoDB y Neo4j
	for i := 10; i <= 12; i++ {
		_ = md.Database("BancosNoSQL").Collection(fmt.Sprintf("Banco%d", i)).Drop(context.TODO())
		_ = md.Database("BancosNoSQL").Collection(fmt.Sprintf("BancoInfo%d", i)).Drop(context.TODO()) // Para info del banco
		info := banksInfo[i]
		_, _ = md.Database("BancosNoSQL").Collection(fmt.Sprintf("BancoInfo%d", i)).InsertOne(context.TODO(), bson.M{"idBanco": info.ID, "nombreBanco": info.Nombre, "encriptacion": info.Encriptacion})
	}
	session := neo.NewSession(context.TODO(), neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	_, _ = session.Run(context.TODO(), "MATCH (n) DETACH DELETE n", nil) // Limpieza total
	for i := 13; i <= 14; i++ {
		info := banksInfo[i]
		_, _ = session.Run(context.TODO(), "CREATE (b:Banco {idBanco: $id, nombreBanco: $nombre, encriptacion: $enc})", map[string]interface{}{"id": info.ID, "nombre": info.Nombre, "enc": info.Encriptacion})
	}
	session.Close(context.TODO())

	fmt.Println("Parseando CSV completo")
	file, err := os.Open("C:/Users/hugho/Desktop/bddsDistri/01 - Practica 2 Dataset.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// Skip header
	_, _ = reader.Read()

	start := time.Now()
	// Pipeline: Un solo canal de entrada para encriptación (Pool Global)
	rawCh := make(chan Record, 500000)
	// Canales de salida por banco para escritura
	writeChs := make([]chan Record, 15)

	var wgEncrypt sync.WaitGroup
	var wgWrite sync.WaitGroup

	// 1. Iniciamos canales y escritores (más de 1 por banco donde es seguro)
	writeWorkersForBank := func(bankId int) int {
		// SQL Server y Neo4j suelen ser más sensibles a concurrencia, mantenemos 1.
		switch bankId {
		case 1, 2, 3, 4, 5, 6, 10, 11, 12:
			return 2
		case 7, 8, 9, 13, 14:
			return 1
		default:
			return 1
		}
	}
	for i := 1; i <= 14; i++ {
		writeChs[i] = make(chan Record, 50000)
		nw := writeWorkersForBank(i)
		for w := 0; w < nw; w++ {
			wgWrite.Add(1)
			go writeWorker(i, writeChs[i], pg, my, sqls, md, neo, &wgWrite)
		}
	}

	// 2. Iniciamos Pool Global de Encriptación (Aprovecha todos los cores)
	numCores := runtime.NumCPU()
	numEncWorkers := numCores * 4 // Balance entre CPU y overhead de goroutines
	if numEncWorkers < 8 {
		numEncWorkers = 8
	}
	fmt.Printf("Iniciando pool de encriptación con %d workers...\n", numEncWorkers)
	for w := 0; w < numEncWorkers; w++ {
		wgEncrypt.Add(1)
		go globalEncryptWorker(rawCh, writeChs, &wgEncrypt)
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

		rawCh <- r
		count++
		if count%50000 == 0 {
			fmt.Printf("Leídos %d registros del CSV...\n", count)
		}
	}

	// Cerrar canal raw para que los workers terminen
	close(rawCh)
	wgEncrypt.Wait()

	// Cerrar canales de escritura para los escritores
	for i := 1; i <= 14; i++ {
		close(writeChs[i])
	}
	wgWrite.Wait()

	elapsed := time.Since(start)
	fmt.Printf("Población completada en %s. Se procesaron e insertaron %d registros.\n", elapsed, count)
}

func globalEncryptWorker(in <-chan Record, writeChs []chan Record, wg *sync.WaitGroup) {
	defer wg.Done()
	for r := range in {
		encryptor := getEncryptor(r.IdBanco)
		var err error
		r.IdEnc, err = encryptor.Encrypt(r.Identificacion)
		if err != nil {
			log.Printf("[EncryptWorker] Error bank %d: %v", r.IdBanco, err)
		}
		r.NomEnc, err = encryptor.Encrypt(r.Nombres)
		if err != nil {
			log.Printf("[EncryptWorker] Error bank %d: %v", r.IdBanco, err)
		}
		r.ApeEnc, err = encryptor.Encrypt(r.Apellidos)
		if err != nil {
			log.Printf("[EncryptWorker] Error bank %d: %v", r.IdBanco, err)
		}
		r.SalEnc, err = encryptor.Encrypt(r.Saldo)
		if err != nil {
			log.Printf("[EncryptWorker] Error bank %d: %v", r.IdBanco, err)
		}
		writeChs[r.IdBanco] <- r
	}
}

func writeWorker(bankId int, ch <-chan Record, pg, my, sqls *sql.DB, md *mongo.Client, neo neo4j.DriverWithContext, wg *sync.WaitGroup) {

	defer wg.Done()
	// Tamaños de batch por motor: ajustados para reducir presión en DB y evitar timeouts.
	batchSize := 500
	switch bankId {
	case 1, 2, 3: // Postgres
		batchSize = 1000
	case 4, 5, 6: // MySQL
		batchSize = 1000
	case 7, 8, 9: // SQL Server
		batchSize = 600
	case 10, 11, 12: // MongoDB
		batchSize = 1200
	case 13, 14: // Neo4j
		batchSize = 200
	}
	var batch []Record

	// Reutilizar sesión Neo4j reduce bastante overhead.
	var neoSession neo4j.SessionWithContext
	if bankId == 13 || bankId == 14 {
		neoSession = neo.NewSession(context.Background(), neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
		defer neoSession.Close(context.Background())
	}

	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		switch bankId {
		case 1, 2, 3: // Postgres
			query := fmt.Sprintf("INSERT INTO Cuenta_Banco%d (nro, id, nombres, apellidos, nroCuenta, idBanco, Saldo) VALUES ", bankId)
			var vals []interface{}
			for i, r := range batch {
				n := i * 7
				query += fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d),", n+1, n+2, n+3, n+4, n+5, n+6, n+7)
				vals = append(vals, r.Nro, r.IdEnc, r.NomEnc, r.ApeEnc, r.NroCuenta, r.IdBanco, r.SalEnc)
			}
			query = query[:len(query)-1] + " ON CONFLICT (nroCuenta) DO NOTHING"
			_, err := pg.ExecContext(ctx, query, vals...)
			if err != nil {
				log.Printf("[WriteWorker %d] Postgres Error: %v", bankId, err)
			}

		case 4, 5, 6: // MySQL
			query := fmt.Sprintf("INSERT IGNORE INTO Cuenta_Banco%d (nro, id, nombres, apellidos, nroCuenta, idBanco, Saldo) VALUES ", bankId)
			var vals []interface{}
			for _, r := range batch {
				query += "(?, ?, ?, ?, ?, ?, ?),"
				vals = append(vals, r.Nro, r.IdEnc, r.NomEnc, r.ApeEnc, r.NroCuenta, r.IdBanco, r.SalEnc)
			}
			query = query[:len(query)-1]
			_, err := my.ExecContext(ctx, query, vals...)
			if err != nil {
				log.Printf("[WriteWorker %d] MySQL Error: %v", bankId, err)
			}

		case 7, 8, 9: // SQL Server (Bulk MERGE)
			// SQL Server limita a 2100 parámetros por statement.
			// Cada fila usa 7 parámetros, por lo que 2100/7 = 300 máximo.
			// Usamos un valor conservador para evitar off-by-one / variaciones del driver.
			const chunkSize = 250 // 250 * 7 = 1750 params
			for s := 0; s < len(batch); s += chunkSize {
				e := s + chunkSize
				if e > len(batch) {
					e = len(batch)
				}
				chunk := batch[s:e]

				var valuesPart string
				var vals []interface{}
				for i, r := range chunk {
					c := i * 7
					valuesPart += fmt.Sprintf("(@p%d, @p%d, @p%d, @p%d, @p%d, @p%d, @p%d),", c+1, c+2, c+3, c+4, c+5, c+6, c+7)
					vals = append(vals, r.Nro, r.IdEnc, r.NomEnc, r.ApeEnc, r.NroCuenta, r.IdBanco, r.SalEnc)
				}
				valuesPart = valuesPart[:len(valuesPart)-1]

				query := fmt.Sprintf(`
					MERGE INTO Cuenta_Banco%d AS target
					USING (VALUES %s) AS src (nro, id, nombres, apellidos, nroCuenta, idBanco, Saldo)
					ON target.nroCuenta = src.nroCuenta
					WHEN NOT MATCHED THEN
						INSERT (nro, id, nombres, apellidos, nroCuenta, idBanco, Saldo)
						VALUES (src.nro, src.id, src.nombres, src.apellidos, src.nroCuenta, src.idBanco, src.Saldo);
				`, bankId, valuesPart)
				_, err := sqls.ExecContext(ctx, query, vals...)
				if err != nil {
					log.Printf("[WriteWorker %d] SQLServer Error: %v", bankId, err)
				}
			}

		case 10, 11, 12: // MongoDB
			coll := md.Database("BancosNoSQL").Collection(fmt.Sprintf("Banco%d", bankId))
			var docs []interface{}
			for _, r := range batch {
				docs = append(docs, bson.M{
					"nro": r.Nro, "id": r.IdEnc, "nombres": r.NomEnc, "apellidos": r.ApeEnc,
					"nroCuenta": r.NroCuenta, "idBanco": r.IdBanco, "Saldo": r.SalEnc,
				})
			}
			opts := options.InsertMany().SetOrdered(false)
			_, err := coll.InsertMany(ctx, docs, opts)
			if err != nil {
				log.Printf("[WriteWorker %d] Mongo Error: %v", bankId, err)
			}

		case 13, 14: // Neo4j
			var nodes []map[string]interface{}
			for _, r := range batch {
				nodes = append(nodes, map[string]interface{}{
					// Alinear nombres de propiedades con lo que leen los bancos (cmd/banks/main.go)
					// y lo que desencripta ASFI.
					"nro":       r.Nro,
					"id":        r.IdEnc,
					"nombres":   r.NomEnc,
					"apellidos": r.ApeEnc,
					"nroCuenta": r.NroCuenta,
					"idBanco":   r.IdBanco,
					"Saldo":     r.SalEnc,
				})
			}

			query := fmt.Sprintf(`
				UNWIND $nodes AS n
				MERGE (c:Cuenta {nroCuenta: n.nroCuenta, idBanco: n.idBanco})
				SET c += n, c.BancoRef = %d
			`, bankId)

			_, err := neoSession.Run(ctx, query, map[string]interface{}{"nodes": nodes})
			if err != nil {
				log.Printf("[WriteWorker %d] Neo4j Error: %v", bankId, err)
			}
		}

		// IMPORTANTE: vaciar lote para no reinsertar (y no degradar el rendimiento).
		batch = batch[:0]
	}

	for r := range ch {
		batch = append(batch, r)
		// Optimizamos lote (más seguro para timeouts y límites)
		if len(batch) >= batchSize {
			flush()
		}
	}
	flush() // Terminar remanentes
}
