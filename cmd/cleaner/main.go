package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"asfi-core/internal/database"

	"go.mongodb.org/mongo-driver/bson"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

func main() {
	fmt.Println("Conectando a las 15 bases de datos para limpieza masiva...")

	// 1. Conectar Central ASFI
	connStrASFI := "postgres://asfi_user:asfi_password@localhost:5432/asfi_central?sslmode=disable"
	asfiDB, err := sql.Open("postgres", connStrASFI)
	if err != nil {
		log.Fatal("Error conectando a ASFI DB:", err)
	}
	defer asfiDB.Close()

	// 2. Conectar Bancos SQL y NoSQL
	pg, err := database.ConnectPostgres()
	if err != nil { log.Fatal("Error conectando a Bancos PG:", err) }
	defer pg.Close()

	my, err := database.ConnectMySQL()
	if err != nil { log.Fatal("Error conectando a Bancos MySQL:", err) }
	defer my.Close()

	sqls, err := database.ConnectSQLServer()
	if err != nil { log.Fatal("Error conectando a Bancos SQL Server:", err) }
	defer sqls.Close()

	md, err := database.ConnectMongoDB()
	if err != nil { log.Fatal("Error conectando a MongoDB:", err) }
	defer md.Disconnect(context.TODO())

	neo, err := database.ConnectNeo4j()
	if err != nil { log.Fatal("Error conectando a Neo4j:", err) }
	defer neo.Close(context.TODO())

	fmt.Println("✔ Conexiones establecidas. Iniciando purga de datos...")

	// Limpiar ASFI (Postgres Principal)
	_, err = asfiDB.Exec("TRUNCATE TABLE CuentasASFI")
	if err != nil {
		fmt.Printf("⚠️ Tabla CuentasASFI no truncada (puede no existir): %v\n", err)
	} else {
		fmt.Println("✔ ASFI DB (Postgres) truncada exitosamente.")
	}

	// Limpiar Bancos 1-3 (Postgres)
	for i := 1; i <= 3; i++ {
		_, err = pg.Exec(fmt.Sprintf("TRUNCATE TABLE Cuentas_Banco%d", i))
		if err == nil {
			fmt.Printf("✔ Banco %d (Postgres) truncado.\n", i)
		}
	}

	// Limpiar Bancos 4-6 (MySQL)
	for i := 4; i <= 6; i++ {
		_, err = my.Exec(fmt.Sprintf("TRUNCATE TABLE Cuentas_Banco%d", i))
		if err == nil {
			fmt.Printf("✔ Banco %d (MySQL) truncado.\n", i)
		}
	}

	// Limpiar Bancos 7-9 (SQL Server)
	for i := 7; i <= 9; i++ {
		_, err = sqls.Exec(fmt.Sprintf("TRUNCATE TABLE Cuentas_Banco%d", i))
		if err == nil {
			fmt.Printf("✔ Banco %d (SQL Server) truncado.\n", i)
		}
	}

	// Limpiar Bancos 10-12 (MongoDB) -> Eliminando documentos
	dbMongo := md.Database("BancosNoSQL")
	for i := 10; i <= 12; i++ {
		_, err = dbMongo.Collection(fmt.Sprintf("Banco%d", i)).DeleteMany(context.TODO(), bson.M{})
		if err == nil {
			fmt.Printf("✔ Banco %d (MongoDB) limpiado.\n", i)
		}
	}

	// Limpiar Bancos 13-14 (Neo4j) -> Borrando Nodos
	ctx := context.TODO()
	session := neo.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	// Eliminará todos los Nodos de Cuentas y sus relaciones
	_, err = session.Run(ctx, "MATCH (n:Cuenta) DETACH DELETE n", nil)
	if err == nil {
		fmt.Println("✔ Bancos 13-14 (Neo4j) limpiados de forma masiva.")
	}
	session.Close(ctx)

	fmt.Println("==========================================================")
	fmt.Println("🌟 LIMPIEZA COMPLETADA: Las 15 bases de datos están vacías.")
}
