package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"sort"
	"time"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"

	"GoTest/internal/utils"
)

var Log = logrus.New()

func InitLogger() {

	// Definir ruta base /logs := "/logs/rest_myapps_orbit.log""
	basePath := "logs"
	logFile := basePath + "/rest_myapps_orbit.log"

	// Asegurar que la ruta existe
	if _, err := os.Stat(basePath); os.IsNotExist(err) {
		os.MkdirAll(basePath, os.ModePerm)
	}

	// Configurar rotación de logs con Lumberjack
	rotator := &lumberjack.Logger{
		Filename:   logFile, // Archivo de logs
		MaxSize:    10,      // Máximo tamaño en MB antes de rotar
		MaxBackups: 7,       // Máximo número de archivos de respaldo
		MaxAge:     30,      // Máximo número de días para conservar logs
		Compress:   true,    // Comprimir logs antiguos
	}

	// Configurar Logrus para escribir en el archivo rotado
	Log.SetOutput(io.MultiWriter(os.Stdout, rotator))

	// Formato JSON con timestamp
	Log.SetFormatter(OrderedJSONFormatter{
		TimestampFormat: time.RFC3339Nano,
		Pretty:          false,
	})

	// Configurar nivel de logging (DEBUG, INFO, ERROR, etc.)
	Log.SetLevel(logrus.DebugLevel)
}

// Aplicar en toda la api
func Info(ctx context.Context, msg string, fields logrus.Fields) {
	write(ctx, logrus.InfoLevel, msg, fields, nil)
}

func Error(ctx context.Context, msg string, err error, fields logrus.Fields) {
	write(ctx, logrus.ErrorLevel, msg, fields, err)
}

func Debug(ctx context.Context, msg string, fields logrus.Fields) {
	write(ctx, logrus.DebugLevel, msg, fields, nil)
}

func write(ctx context.Context, level logrus.Level, msg string, fields logrus.Fields, err error) {
	if fields == nil {
		fields = logrus.Fields{}
	}

	traceID := utils.GetTraceID(ctx)
	if traceID != "" {
		fields["traceId"] = traceID
	}

	fields["ts"] = time.Now().UTC().Format(time.RFC3339Nano)

	if err != nil {
		fields["error"] = err.Error()
	}

	entry := Log.WithFields(fields)

	switch level {
	case logrus.DebugLevel:
		entry.Debug(msg)
	case logrus.InfoLevel:
		entry.Info(msg)
	case logrus.ErrorLevel:
		entry.Error(msg)
	default:
		entry.Info(msg)
	}
}

// =======================================================
type OrderedJSONFormatter struct {
	TimestampFormat string
	Pretty          bool
}

func (f OrderedJSONFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	tsFormat := f.TimestampFormat
	if tsFormat == "" {
		tsFormat = time.RFC3339Nano
	}

	data := make(map[string]any, len(entry.Data))
	for k, v := range entry.Data {
		data[k] = v
	}

	traceID, _ := data["traceId"].(string)
	delete(data, "traceId")

	if _, ok := data["ts"]; !ok {
		data["ts"] = entry.Time.UTC().Format(tsFormat)
	}
	ts, _ := data["ts"]
	delete(data, "ts")

	errVal, hasErr := data["error"]
	delete(data, "error")

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b bytes.Buffer
	writeIndent := func() {}
	newLine := func() {}
	space := ""
	indent1 := ""
	//indent2 := ""
	if f.Pretty {
		writeIndent = func() { b.WriteString(indent1) }
		newLine = func() { b.WriteByte('\n') }
		space = " "
		indent1 = "  "
		//indent2 = "    "
	}

	b.WriteByte('{')
	newLine()

	first := true
	writeKV := func(k string, v any) error {
		if !first {
			b.WriteByte(',')
			newLine()
		}
		first = false
		writeIndent()
		kb, _ := json.Marshal(k)
		b.Write(kb)
		b.WriteByte(':')
		b.WriteString(space)
		vb, err := json.Marshal(v)
		if err != nil {
			return err
		}
		b.Write(vb)
		return nil
	}

	if traceID != "" {
		if err := writeKV("traceId", traceID); err != nil {
			return nil, err
		}
	}
	if err := writeKV("ts", ts); err != nil {
		return nil, err
	}
	if err := writeKV("level", entry.Level.String()); err != nil {
		return nil, err
	}
	if err := writeKV("msg", entry.Message); err != nil {
		return nil, err
	}
	if hasErr {
		if err := writeKV("error", errVal); err != nil {
			return nil, err
		}
	}

	for _, k := range keys {
		if err := writeKV(k, data[k]); err != nil {
			return nil, err
		}
	}

	newLine()
	if f.Pretty {
		b.WriteString("")
	}
	b.WriteByte('}')
	b.WriteByte('\n')

	return b.Bytes(), nil
}
