package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"asfi-core/pkg/crypto"
	_ "github.com/lib/pq"
)

type CuentaResponse struct {
	Nro       int    `json:"nro"`
	ID        string `json:"id"`
	Nombres   string `json:"nombres"`
	Apellidos string `json:"apellidos"`
	NroCuenta string `json:"nroCuenta"`
	IdBanco   int    `json:"idBanco"`
	Saldo     string `json:"Saldo"`
}

type BancoInfo struct {
	ID           int    `json:"idBanco"`
	Nombre       string `json:"nombreBanco"`
	Encriptacion string `json:"encriptacion"`
}

var (
	tipoCambioOficial float64 = 6.96
	tcMutex           sync.RWMutex
	auditLogger       *log.Logger
	duplicateLogger   *log.Logger
	asfiDB            *sql.DB

	// Encryptors
	caesar    = crypto.NewCaesar(5)
	atbash    = crypto.NewAtbash()
	vigenere  = crypto.NewVigenere("ASFI2026")
	playfair  = crypto.NewPlayfair([]byte("BOLIVIA"))
	hill, _   = crypto.NewHill(3, 3, 2, 5)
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

func updateTipoCambio() {
	for {
		time.Sleep(3 * time.Second) // Tipo de cambio varía cada 3 segundos
		// Simular oscilación ±0.9999 de forma aleatoria
		pseudoRand := (float64(time.Now().UnixNano()%19999) / 10000.0) - 0.9999
		newTC := 6.96 + pseudoRand

		tcMutex.Lock()
		tipoCambioOficial = newTC
		tcMutex.Unlock()

		auditLogger.Printf("TIPO_CAMBIO_ACTUALIZADO: %f\n", newTC)
	}
}

func generateVerificationCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return fmt.Sprintf("%08X", b)
}

func processBank(bankId int, wg *sync.WaitGroup) {
	defer wg.Done()

	start := time.Now()

	// Fetch data from Bank API
	url := fmt.Sprintf("http://localhost:%d/api/cuentas", 9500+bankId)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("Error conectando con Banco %d: %v", bankId, err)
		return
	}
	defer resp.Body.Close()

	var cuentas []CuentaResponse
	if err := json.NewDecoder(resp.Body).Decode(&cuentas); err != nil {
		log.Printf("Error decodificando respuesta Banco %d: %v", bankId, err)
		return
	}

	enc := getEncryptor(bankId)

	var batch []CuentaResponse
	const batchSize = 500
	var processed int

	flush := func(records []CuentaResponse) {
		if len(records) == 0 {
			return
		}

		query := `INSERT INTO CuentasASFI (nro, id, nombres, apellidos, nroCuenta, idBanco, Saldo, SaldoBs, TipoCambio, FechaConversion, CodigoVerificacion, DecryptTime) VALUES `
		var vals []interface{}

		tcMutex.RLock()
		tc := tipoCambioOficial
		tcMutex.RUnlock()

		validRow := 0
		for _, c := range records {
			// Decrypt values
			startDec := time.Now()
			idDec, errID := enc.Decrypt(c.ID)
			nomDec, errNom := enc.Decrypt(c.Nombres)
			apeDec, errApe := enc.Decrypt(c.Apellidos)
			saldoDec, errSal := enc.Decrypt(c.Saldo)
			decryptDuration := time.Since(startDec)

			if errID != nil || errNom != nil || errApe != nil || errSal != nil {
				log.Printf("Error decrypting record banco %d nroCuenta %s: id=%v nom=%v ape=%v sal=%v",
					bankId, c.NroCuenta, errID, errNom, errApe, errSal)
				continue
			}

			saldoUSD, err := strconv.ParseFloat(saldoDec, 64)
			if err != nil {
				log.Printf("Error parsing saldo '%s': %v", saldoDec, err)
				continue
			}

			saldoBs := saldoUSD * tc
			codigoVerif := generateVerificationCode()
			now := time.Now()

			n := validRow * 12
			query += fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d),",
				n+1, n+2, n+3, n+4, n+5, n+6, n+7, n+8, n+9, n+10, n+11, n+12)
			vals = append(vals, c.Nro, idDec, nomDec, apeDec, c.NroCuenta, c.IdBanco, saldoUSD, saldoBs, tc, now, codigoVerif, decryptDuration.String())
			validRow++

			// Audit Log
			auditLogger.Printf("SUCCESS | BancoId: %d | CuentaId: %s | TC: %.4f | USD: %.4f | BS: %.4f | Code: %s | DecryptTime: %s",
				c.IdBanco, c.NroCuenta, tc, saldoUSD, saldoBs, codigoVerif, decryptDuration)
		}

		if len(vals) == 0 {
			return
		}

		query = query[:len(query)-1] + " ON CONFLICT (nroCuenta) DO NOTHING RETURNING nroCuenta"
		rows, err := asfiDB.Query(query, vals...)
		if err != nil {
			log.Printf("Error bulk insert banco %d: %v", bankId, err)
			return
		}
		defer rows.Close()

		insertedMap := make(map[string]bool)
		for rows.Next() {
			var nroCta string
			if err := rows.Scan(&nroCta); err == nil {
				insertedMap[nroCta] = true
				processed++
			}
		}

		// Log duplicates
		for _, c := range records {
			if !insertedMap[c.NroCuenta] {
				duplicateLogger.Printf("DUPLICATE | BancoId: %d | CuentaId: %s", bankId, c.NroCuenta)
			}
		}
	}

	for _, c := range cuentas {
		batch = append(batch, c)
		if len(batch) >= batchSize {
			flush(batch)
			batch = nil
		}
	}
	flush(batch)

	elapsed := time.Since(start)
	fmt.Printf("[ASFI] Banco %d procesado en %s (%d cuentas)\n", bankId, elapsed, processed)
}

func main() {
	var err error

	// Setup Audit Log
	f, err := os.OpenFile("audit.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	auditLogger = log.New(f, "", log.LstdFlags)

	// Setup Duplicate Log
	fd, err := os.OpenFile("duplicate_records.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	// Note: fd is not closed here because duplicateLogger needs it. 
	// In a long-running app, we might want to manage this better, 
	// but following existing pattern for auditLogger.
	duplicateLogger = log.New(fd, "", log.LstdFlags)

	// Connect to ASFI Central Postgres
	connStr := "postgres://asfi_user:asfi_password@localhost:5432/asfi_central?sslmode=disable"
	asfiDB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer asfiDB.Close()

	// Configure connection pooling to avoid socket exhaustion
	asfiDB.SetMaxOpenConns(50)
	asfiDB.SetMaxIdleConns(25)
	asfiDB.SetConnMaxLifetime(5 * time.Minute)

	// Initial setup schema
	_, _ = asfiDB.Exec("DROP TABLE IF EXISTS BancosASFI CASCADE")
	_, _ = asfiDB.Exec("DROP TABLE IF EXISTS CuentasASFI")

	_, _ = asfiDB.Exec(`
		CREATE TABLE BancosASFI (
			idBanco INT PRIMARY KEY,
			nombreBanco VARCHAR(100),
			encriptacion VARCHAR(100)
		)
	`)

	_, _ = asfiDB.Exec(`
		CREATE TABLE CuentasASFI (
			nro INT,
			id VARCHAR(50),
			nombres TEXT,
			apellidos TEXT,
			nroCuenta VARCHAR(50) PRIMARY KEY,
			idBanco INT REFERENCES BancosASFI(idBanco),
			Saldo DECIMAL(18,4),
			SaldoBs DECIMAL(18,4),
			TipoCambio DECIMAL(10,4),
			FechaConversion TIMESTAMP,
			CodigoVerificacion CHAR(8),
			DecryptTime VARCHAR(50)
		)
	`)

	// Cargar claves asimétricas del disco (generadas por el Seeder)
	fmt.Println("Cargando claves asimétricas desde crypto_keys.json...")
	loadedRSA, loadedECC, loadedElG, keyErr := crypto.LoadKeys()
	if keyErr != nil {
		log.Printf("ADVERTENCIA: No se pudieron cargar claves desde disco (%v). Los bancos RSA/ECC/ElGamal fallarán en desencriptar.", keyErr)
	} else {
		rsaCip = loadedRSA
		eccCip = loadedECC
		elgCip = loadedElG
		fmt.Println("✔ Claves asimétricas cargadas correctamente.")
	}

	// Evitar data races en RSA: rsa.PrivateKey precalcula internamente estructuras
	// al hacer decrypt; precalcular una sola vez antes de lanzar concurrencia.
	if rsaCip != nil && rsaCip.PrivateKey != nil {
		rsaCip.PrivateKey.Precompute()
	}

	// Cargar claves asimétricas... (omitted for brevity in search)

	// Pre-populate BancosASFI
	fmt.Println("Pre-poblando tabla BancosASFI...")
	for bankId := 1; bankId <= 14; bankId++ {
		bankUrl := fmt.Sprintf("http://localhost:%d/api/banco", 9500+bankId)
		respInfo, err := http.Get(bankUrl)
		if err != nil {
			log.Printf("Aviso: No se pudo obtener info del Banco %d: %v", bankId, err)
			continue
		}
		var info BancoInfo
		if err := json.NewDecoder(respInfo.Body).Decode(&info); err != nil {
			log.Printf("Error decodificando info Banco %d: %v", bankId, err)
		} else {
			_, _ = asfiDB.Exec("INSERT INTO BancosASFI (idBanco, nombreBanco, encriptacion) VALUES ($1, $2, $3) ON CONFLICT (idBanco) DO UPDATE SET nombreBanco = $2, encriptacion = $3",
				info.ID, info.Nombre, info.Encriptacion)
		}
		respInfo.Body.Close()
	}

	// Start exchange rate goroutine
	go updateTipoCambio()

	auditLogger.Printf("SISTEMA INICIADO - TIPO CAMBIO INICIAL: %f\n", tipoCambioOficial)

	fmt.Println("Iniciando Barrido Paralelo de 14 Bancos...")

	var wg sync.WaitGroup
	startAll := time.Now()

	// Launch Goroutines per bank
	for bankId := 1; bankId <= 14; bankId++ {
		wg.Add(1)
		go processBank(bankId, &wg)
	}

	wg.Wait()
	elapsedAll := time.Since(startAll)

	fmt.Printf("Barrido Paralelo Completado en: %s\n", elapsedAll)
	auditLogger.Printf("BARRIDO COMPLETADO. TIEMPO TOTAL: %s\n", elapsedAll)
}
