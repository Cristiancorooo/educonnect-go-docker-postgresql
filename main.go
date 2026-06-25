package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

type Nota struct {
	ID         int     `json:"id"`
	Estudiante string  `json:"estudiante"`
	Materia    string  `json:"materia"`
	Nota       float64 `json:"nota"`
	Estado     string  `json:"estado"`
}

var db *sql.DB

func main() {
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable", dbHost, dbUser, dbPassword, dbName)

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}
	defer db.Close()

	inicializarDB()

	// Endpoints HTML (para el navegador)
	http.HandleFunc("/notas", paginaNotas)
	http.HandleFunc("/notas/aprobados", paginaAprobados)
	http.HandleFunc("/notas/reprobados", paginaReprobados)

	// Endpoints JSON (para la terminal / API)
	http.HandleFunc("/api/notas", apiNotas)
	http.HandleFunc("/api/notas/aprobados", apiAprobados)
	http.HandleFunc("/api/notas/reprobados", apiReprobados)

	fmt.Println("===========================================")
	fmt.Println("  Servidor EduConnect corriendo en :8080  ")
	fmt.Println("===========================================")
	fmt.Println("  NAVEGADOR:")
	fmt.Println("    /notas              -> Tabla completa")
	fmt.Println("    /notas/aprobados    -> Solo aprobados")
	fmt.Println("    /notas/reprobados   -> Solo reprobados")
	fmt.Println("  TERMINAL (JSON):")
	fmt.Println("    /api/notas")
	fmt.Println("    /api/notas/aprobados")
	fmt.Println("    /api/notas/reprobados")
	fmt.Println("===========================================")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func inicializarDB() {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS notas (
			id          SERIAL PRIMARY KEY,
			estudiante  VARCHAR(100) NOT NULL,
			materia     VARCHAR(100) NOT NULL,
			nota        NUMERIC(4,2) NOT NULL,
			estado      VARCHAR(10) GENERATED ALWAYS AS (
				CASE WHEN nota >= 7 THEN 'Aprobado' ELSE 'Reprobado' END
			) STORED
		);
	`)
	if err != nil {
		log.Fatalf("Error al crear la tabla: %v", err)
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM notas").Scan(&count)
	if count == 0 {
		_, err = db.Exec(`
			INSERT INTO notas (estudiante, materia, nota) VALUES
			('Ana García',     'Interfaces de Usuario', 9.5),
			('Luis Pérez',     'Interfaces de Usuario', 6.8),
			('María López',    'Interfaces de Usuario', 4.2),
			('Carlos Ruiz',    'Interfaces de Usuario', 8.0),
			('Sofía Torres',   'Interfaces de Usuario', 7.5),
			('Diego Morales',  'Interfaces de Usuario', 3.9),
			('Valentina Díaz', 'Interfaces de Usuario', 10.0),
			('Andrés Castro',  'Interfaces de Usuario', 5.5);
		`)
		if err != nil {
			log.Fatalf("Error al insertar datos: %v", err)
		}
		log.Println("✔ Datos de ejemplo insertados correctamente.")
	}
}

func consultarNotas(filtro string) ([]Nota, error) {
	query := fmt.Sprintf("SELECT id, estudiante, materia, nota, estado FROM notas %s ORDER BY id", filtro)
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notas []Nota
	for rows.Next() {
		var n Nota
		if err := rows.Scan(&n.ID, &n.Estudiante, &n.Materia, &n.Nota, &n.Estado); err != nil {
			return nil, err
		}
		notas = append(notas, n)
	}
	return notas, nil
}

// ─── HTML handlers ───────────────────────────────────────────────────────────

func paginaNotas(w http.ResponseWriter, r *http.Request) {
	notas, _ := consultarNotas("")
	renderTabla(w, notas, "Todas las Notas", "")
}

func paginaAprobados(w http.ResponseWriter, r *http.Request) {
	notas, _ := consultarNotas("WHERE estado = 'Aprobado'")
	renderTabla(w, notas, "Estudiantes Aprobados", "aprobado")
}

func paginaReprobados(w http.ResponseWriter, r *http.Request) {
	notas, _ := consultarNotas("WHERE estado = 'Reprobado'")
	renderTabla(w, notas, "Estudiantes Reprobados", "reprobado")
}

func renderTabla(w http.ResponseWriter, notas []Nota, titulo string, filtro string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	filas := ""
	for _, n := range notas {
		estadoClass := "aprobado"
		if n.Estado == "Reprobado" {
			estadoClass = "reprobado"
		}
		filas += fmt.Sprintf(`
		<tr>
			<td>%d</td>
			<td>%s</td>
			<td>%s</td>
			<td><strong>%.2f</strong></td>
			<td><span class="badge %s">%s</span></td>
		</tr>`, n.ID, n.Estudiante, n.Materia, n.Nota, estadoClass, n.Estado)
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>EduConnect – %s</title>
  <style>
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body {
      font-family: 'Segoe UI', sans-serif;
      background: #e8ecf0;
      min-height: 100vh;
      display: flex;
      flex-direction: column;
      align-items: center;
      padding: 40px 20px;
    }
    h1 {
      color: #1a2e4a;
      font-size: 2rem;
      text-align: center;
      text-transform: uppercase;
      letter-spacing: 2px;
      margin-bottom: 8px;
    }
    .subtitle {
      color: #5a7a9a;
      font-size: 0.95rem;
      margin-bottom: 30px;
      text-align: center;
    }
    .nav {
      display: flex;
      gap: 12px;
      margin-bottom: 30px;
      flex-wrap: wrap;
      justify-content: center;
    }
    .nav a {
      padding: 8px 20px;
      border-radius: 6px;
      text-decoration: none;
      font-weight: 600;
      font-size: 0.9rem;
      background: #fff;
      color: #1a2e4a;
      border: 2px solid #1a2e4a;
      transition: all 0.2s;
    }
    .nav a:hover, .nav a.active {
      background: #1a2e4a;
      color: #fff;
    }
    .card {
      background: #fff;
      border-radius: 12px;
      box-shadow: 0 4px 20px rgba(0,0,0,0.12);
      overflow: hidden;
      width: 100%%;
      max-width: 860px;
    }
    .card-header {
      background: #1a2e4a;
      color: #fff;
      text-align: center;
      padding: 18px 24px;
      font-size: 1.2rem;
      font-weight: 600;
    }
    table {
      width: 100%%;
      border-collapse: collapse;
    }
    thead th {
      background: #f0f4f8;
      color: #1a2e4a;
      padding: 14px 16px;
      text-align: center;
      font-weight: 700;
      font-size: 0.9rem;
      text-transform: uppercase;
      letter-spacing: 0.5px;
      border-bottom: 2px solid #d0d8e4;
    }
    tbody td {
      padding: 13px 16px;
      text-align: center;
      border-bottom: 1px solid #eef1f5;
      color: #2c3e50;
      font-size: 0.95rem;
    }
    tbody tr:last-child td { border-bottom: none; }
    tbody tr:hover { background: #f7f9fc; }
    .badge {
      display: inline-block;
      padding: 4px 14px;
      border-radius: 20px;
      font-weight: 700;
      font-size: 0.82rem;
      letter-spacing: 0.5px;
    }
    .badge.aprobado  { background: #d4edda; color: #155724; }
    .badge.reprobado { background: #f8d7da; color: #721c24; }
    .footer {
      margin-top: 20px;
      font-size: 0.8rem;
      color: #8a9bb0;
      text-align: center;
    }
    .total-row {
      background: #f0f4f8;
      font-weight: 700;
    }
  </style>
</head>
<body>
  <h1>Tabla de Calificaciones</h1>
  <p class="subtitle">Sistema EduConnect – Hoja de calificación de clase</p>

  <nav class="nav">
    <a href="/notas" %s>Todas las Notas</a>
    <a href="/notas/aprobados" %s>✔ Aprobados</a>
    <a href="/notas/reprobados" %s>✘ Reprobados</a>
  </nav>

  <div class="card">
    <div class="card-header">%s</div>
    <table>
      <thead>
        <tr>
          <th>#</th>
          <th>Estudiante</th>
          <th>Materia</th>
          <th>Nota (sobre 10)</th>
          <th>Estado</th>
        </tr>
      </thead>
      <tbody>
        %s
        <tr class="total-row">
          <td colspan="3">Total de estudiantes</td>
          <td colspan="2">%d</td>
        </tr>
      </tbody>
    </table>
  </div>
  <p class="footer">Nota: 7.0 o más = Aprobado &nbsp;|&nbsp; Menor a 7.0 = Reprobado</p>
</body>
</html>`,
		titulo,
		map[string]string{"": "class=\"active\"", "aprobado": "", "reprobado": ""}[filtro],
		map[string]string{"": "", "aprobado": "class=\"active\"", "reprobado": ""}[filtro],
		map[string]string{"": "", "aprobado": "", "reprobado": "class=\"active\""}[filtro],
		titulo,
		filas,
		len(notas),
	)

	fmt.Fprint(w, html)
}

// ─── JSON handlers ────────────────────────────────────────────────────────────

func apiNotas(w http.ResponseWriter, r *http.Request) {
	notas, _ := consultarNotas("")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notas)
}

func apiAprobados(w http.ResponseWriter, r *http.Request) {
	notas, _ := consultarNotas("WHERE estado = 'Aprobado'")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notas)
}

func apiReprobados(w http.ResponseWriter, r *http.Request) {
	notas, _ := consultarNotas("WHERE estado = 'Reprobado'")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notas)
}
