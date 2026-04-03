package database

import (
	"context"
	"database/sql"
	
	_ "github.com/lib/pq"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/denisenkom/go-mssqldb"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// ConnectPostgres connects to the banks PostgreSQL container
func ConnectPostgres() (*sql.DB, error) {
	connStr := "postgres://banks_user:banks_password@localhost:5433/banks_pg_default?sslmode=disable"
	return sql.Open("postgres", connStr)
}

// ConnectMySQL connects to the MySQL container
func ConnectMySQL() (*sql.DB, error) {
	connStr := "banks_user:banks_password@tcp(localhost:3306)/banks_mysql_default"
	return sql.Open("mysql", connStr)
}

// ConnectSQLServer connects to the SQL Server container
func ConnectSQLServer() (*sql.DB, error) {
	connStr := "sqlserver://sa:Banks_Password123!@localhost:1433"
	return sql.Open("sqlserver", connStr)
}

// ConnectMongoDB connects to the MongoDB container
func ConnectMongoDB() (*mongo.Client, error) {
	clientOptions := options.Client().ApplyURI("mongodb://root:root_password@localhost:27017")
	return mongo.Connect(context.TODO(), clientOptions)
}

// ConnectNeo4j connects to the Neo4j container
func ConnectNeo4j() (neo4j.DriverWithContext, error) {
	return neo4j.NewDriverWithContext("bolt://localhost:7687", neo4j.BasicAuth("neo4j", "neo4j_password", ""))
}
