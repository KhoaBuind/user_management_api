package pgx

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"
	"user_management_api/pkg/logger"

	"github.com/jackc/pgx/v5/tracelog"
	"github.com/rs/zerolog"
)

type PgxZerologTracer struct {
	Logger         zerolog.Logger
	SlowQueryLimit time.Duration
}

type QueryInfo struct {
	QueryName     string
	OperationType string
	CleanSQL      string
	OriginalSQL   string
}

func (t *PgxZerologTracer) Log(ctx context.Context, level tracelog.LogLevel, msg string, data map[string]any) {
	sql, _ := data["sql"].(string)
	args, _ := data["args"].([]any)
	duration, _ := data["duration"].(time.Duration)

	queryInfo := parseSQL(sql)
	var finalSQL string
	if len(args) > 0 {
		finalSQL = replacePlaceholders(queryInfo.CleanSQL, args)
	} else {
		finalSQL = queryInfo.CleanSQL
	}
	baseLogger := t.Logger.With().
		Str("trace_id", logger.GetTraceId(ctx)).
		Dur("duration", duration).
		Str("SQL ORIGIN", queryInfo.OriginalSQL).
		Str("Query NAME", queryInfo.QueryName).
		Str("Clean SQL", finalSQL).
		Str("OPERATION TYPE", queryInfo.OperationType).
		Interface("args", args)
	logger := baseLogger.Logger()
	if msg == "Query" && duration > t.SlowQueryLimit {
		logger.Warn().Str("Event", "Query").Msg("Slow query")
		return
	}

	if msg == "Query" {
		logger.Warn().Str("Event", "Query").Msg("Excuted Query")
	}
}

var (
	sqlcNameRegex = regexp.MustCompile(`-- name:\s*(\w+)\s*:(\w+)`)
	spaceRegex    = regexp.MustCompile(`\s+`)
	commentRegex  = regexp.MustCompile(`-- [^\r\n]*`)
)

func parseSQL(sql string) QueryInfo {
	info := QueryInfo{
		OriginalSQL: sql,
	}
	if matches := sqlcNameRegex.FindStringSubmatch(sql); len(matches) == 3 {
		info.QueryName = matches[1]
		info.OperationType = strings.ToUpper(matches[2])
	}

	cleanSql := commentRegex.ReplaceAllString(sql, "")
	cleanSql = strings.TrimSpace(cleanSql)
	cleanSql = spaceRegex.ReplaceAllString(cleanSql, " ")
	info.CleanSQL = cleanSql

	return info
}

func formatArgs(args any) string {
	val := reflect.ValueOf(args)
	if args == nil || val.Kind() == reflect.Ptr && val.IsNil() {
		return "NULL"
	}
	if val.Kind() == reflect.Ptr {
		args = val.Elem().Interface()
	}

	switch v := args.(type) {
	case string:
		return fmt.Sprintf("'%s'", strings.ReplaceAll(v, "'", "''"))
	case bool:
		return fmt.Sprintf("'%t'", v)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	case float32, float64:
		return fmt.Sprintf("%f", v)
	case time.Time:
		return fmt.Sprintf("'%s'", v.Format("2006-01-02 15:04:05"))
	case nil:
		return "NULL"
	default:
		return fmt.Sprintf("'%s'", strings.ReplaceAll(fmt.Sprintf("%v", v), "'", "''"))
	}
}

func replacePlaceholders(sql string, args []any) string {
	for i, args := range args {
		placeholders := fmt.Sprintf("$%d", i+1)
		sql = strings.ReplaceAll(sql, placeholders, formatArgs(args))
	}
	return sql
}
