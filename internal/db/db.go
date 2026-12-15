// Paquete db gestiona la conexión y el esquema de la base de datos PostgreSQL (Supabase)
package db

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// Inicializar abre la conexión a PostgreSQL y aplica las migraciones necesarias.
// Configura pgx para que NO use prepared statements: el pooler de Supabase en modo
// Transaction reutiliza conexiones de forma agresiva y el caché de statements de pgx
// produce el error "prepared statement already exists" (SQLSTATE 42P05).
func Inicializar(databaseURL string) (*sql.DB, error) {
	cfg, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parsear DATABASE_URL: %w", err)
	}

	// Modo "simple protocol": pgx envía las queries sin PREPARE/BIND/EXECUTE.
	// Es la forma recomendada de conectar a través de PgBouncer / Supabase pooler
	// en modo Transaction. La conversión de tipos (time.Time, int, etc.) sigue
	// funcionando porque pgx serializa los parámetros antes de enviarlos.
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	connStr := stdlib.RegisterConnConfig(cfg)
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	if err := aplicarEsquema(db); err != nil {
		return nil, err
	}

	log.Println("Base de datos PostgreSQL inicializada correctamente")
	return db, nil
}

// aplicarEsquema crea las tablas si no existen, ejecutando cada sentencia individualmente
// (pgx no admite múltiples sentencias en un solo Exec)
func aplicarEsquema(db *sql.DB) error {
	sentencias := []string{
		`CREATE TABLE IF NOT EXISTS jugadores (
			id      SERIAL PRIMARY KEY,
			nombre  TEXT NOT NULL UNIQUE,
			color   TEXT NOT NULL DEFAULT '#6c757d',
			avatar  TEXT NOT NULL DEFAULT 'ms-planeswalker'
		)`,
		`CREATE TABLE IF NOT EXISTS temporadas (
			id     SERIAL PRIMARY KEY,
			anio   INTEGER NOT NULL UNIQUE,
			estado TEXT NOT NULL DEFAULT 'activa' CHECK(estado IN ('activa', 'cerrada'))
		)`,
		`CREATE TABLE IF NOT EXISTS sesiones (
			id           SERIAL PRIMARY KEY,
			temporada_id INTEGER NOT NULL REFERENCES temporadas(id),
			fecha        DATE NOT NULL,
			descripcion  TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS resultados (
			id         SERIAL PRIMARY KEY,
			sesion_id  INTEGER NOT NULL REFERENCES sesiones(id) ON DELETE CASCADE,
			jugador_id INTEGER NOT NULL REFERENCES jugadores(id),
			UNIQUE(sesion_id, jugador_id)
		)`,
		`CREATE TABLE IF NOT EXISTS victorias (
			id            SERIAL PRIMARY KEY,
			resultado_id  INTEGER NOT NULL REFERENCES resultados(id) ON DELETE CASCADE,
			rival_id      INTEGER NOT NULL REFERENCES jugadores(id)
		)`,
		`CREATE TABLE IF NOT EXISTS colores_jugados (
			id           SERIAL PRIMARY KEY,
			resultado_id INTEGER NOT NULL REFERENCES resultados(id) ON DELETE CASCADE,
			color        TEXT NOT NULL CHECK(color IN ('W', 'U', 'B', 'R', 'G'))
		)`,
		// Próximo draft: una sola fila (id = 1) con la fecha y hora que apunta el admin. Es la hora
		// de la quedada tal cual, sin zona horaria (TIMESTAMP, no TIMESTAMPTZ): la cuenta atrás la
		// calcula el navegador de cada uno con su hora local
		`CREATE TABLE IF NOT EXISTS proximo_draft (
			id     INTEGER PRIMARY KEY CHECK (id = 1),
			cuando TIMESTAMP NOT NULL
		)`,
		// Dudas de la mesa que se envían desde el reglamento (como mucho MaxDudasPendientes sin
		// resolver); el admin las revisa y acaban como escenarios en la siguiente tanda
		`CREATE TABLE IF NOT EXISTS dudas (
			id       SERIAL PRIMARY KEY,
			texto    TEXT NOT NULL,
			autor    TEXT NOT NULL DEFAULT '',
			creada   TIMESTAMPTZ NOT NULL DEFAULT now(),
			resuelta BOOLEAN NOT NULL DEFAULT false
		)`,
		// Migraciones idempotentes de columnas añadidas después (pgx admite ADD COLUMN IF NOT EXISTS)
		`ALTER TABLE jugadores ADD COLUMN IF NOT EXISTS activo BOOLEAN NOT NULL DEFAULT true`,
		`ALTER TABLE resultados ADD COLUMN IF NOT EXISTS notas TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sesiones ADD COLUMN IF NOT EXISTS enfrentamiento_unico BOOLEAN NOT NULL DEFAULT false`,
		`ALTER TABLE sesiones ADD COLUMN IF NOT EXISTS coleccion TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sesiones ADD COLUMN IF NOT EXISTS rondas_sugeridas BOOLEAN NOT NULL DEFAULT false`,
		// Correcciones de datos idempotentes: el avatar "Nieve" se guardaba como ms-snow,
		// que no existe en Mana Font (se veía vacío); la clase correcta es ms-s
		`UPDATE jugadores SET avatar = 'ms-s' WHERE avatar = 'ms-snow'`,
		`CREATE INDEX IF NOT EXISTS idx_sesiones_temporada ON sesiones(temporada_id)`,
		`CREATE INDEX IF NOT EXISTS idx_resultados_sesion ON resultados(sesion_id)`,
		`CREATE INDEX IF NOT EXISTS idx_resultados_jugador ON resultados(jugador_id)`,
		`CREATE INDEX IF NOT EXISTS idx_victorias_resultado ON victorias(resultado_id)`,
		`CREATE INDEX IF NOT EXISTS idx_victorias_rival ON victorias(rival_id)`,
		// Row Level Security sin políticas: cierra la API REST de Supabase (roles anon y
		// authenticated) a todas las tablas. La app no se ve afectada: conecta por Postgres con el
		// usuario dueño de las tablas, que se salta RLS (no usar FORCE ROW LEVEL SECURITY).
		// Repetirlo no hace nada. Al añadir una tabla, añádela también aquí
		`ALTER TABLE jugadores ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE temporadas ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE sesiones ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE resultados ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE victorias ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE colores_jugados ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE proximo_draft ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE dudas ENABLE ROW LEVEL SECURITY`,
	}

	for _, s := range sentencias {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}
