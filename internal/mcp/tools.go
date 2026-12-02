package mcp

// The business tools of this build (MCP-02). Each one mirrors a `--json` command
// and answers with the very envelope that command serves: the JSON is written by
// the same internal/output function, so parity is not a resemblance, it is the
// same bytes (docs/ARRANQUE.md:132, P-10).
//
// Tools arrive with the use case they mirror. The eight of docs/ARRANQUE.md:353
// include five whose commands do not exist yet (search, show, office, unit):
// inventing them here would be inventing the answers.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/output"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisteredTools is the read-only set this build serves.
func RegisteredTools() []Tool {
	return []Tool{deadlineTool(), calendarTool(), dataStatusTool(), unitTool()}
}

// deadlineTool mirrors `tramites deadline --json`.
func deadlineTool() Tool {
	const name = "calcular_plazo"
	const description = `Calcula un plazo administrativo con los calendarios oficiales de días inhábiles y explica el cómputo: la regla, el día de inicio, cada día saltado con su motivo y su fuente, y el vencimiento. Responde con el mismo JSON que "tramites deadline --json". El resultado es orientativo: manda la notificación y el órgano. Sin calendario transcrito para ese año o ámbito devuelve el error calendar_missing en vez de suponer festivos; con assume_no_holidays=true (la única salida de emergencia, docs/plazos.md §3.6) cuenta solo con sábados y domingos y ningún festivo declarado, y el resultado sale provisional con el aviso calendar_assumed. Las fiestas locales solo entran si las añades en extra_inhabil.`
	return Tool{
		Name:        name,
		Description: description,
		Register: func(s *sdk.Server) {
			sdk.AddTool(s, &sdk.Tool{Name: name, Description: description}, deadlineHandler)
		},
	}
}

type deadlineInput struct {
	From             string   `json:"from" jsonschema:"fecha civil YYYY-MM-DD de la notificación que inicia el plazo (art. 30.3: el cómputo empieza el día siguiente)"`
	Amount           int      `json:"amount" jsonschema:"unidades a contar, al menos 1"`
	Unit             string   `json:"unit" jsonschema:"unidad: business_days, calendar_days, months o years (hours se rechaza: necesita la hora y el minuto de la notificación)"`
	Scope            []string `json:"scope" jsonschema:"territorio o territorios: state, region:AN, region:AR, region:AS (con dos rige el art. 30.6)"`
	ExtraInhabil     []string `json:"extra_inhabil,omitempty" jsonschema:"fiestas locales que añade el usuario, YYYY-MM-DD, marcadas como añadidas y nunca como dato oficial"`
	AssumeNoHolidays bool     `json:"assume_no_holidays,omitempty" jsonschema:"salida de emergencia (docs/plazos.md §3.6): true para computar solo con sábados y domingos y ningún festivo declarado aunque el calendario no esté transcrito; el resultado sale provisional con el aviso calendar_assumed. Con false (el valor por defecto) no cambia nada: un año o ámbito sin calendario sigue siendo calendar_missing"`
}

func deadlineHandler(_ context.Context, _ *sdk.CallToolRequest, in *deadlineInput) (*sdk.CallToolResult, any, error) {
	res, err := app.Deadline(app.DeadlineInput{
		From:             in.From,
		Amount:           in.Amount,
		Unit:             in.Unit,
		Scopes:           in.Scope,
		ExtraNonWorking:  in.ExtraInhabil,
		AssumeNoHolidays: in.AssumeNoHolidays,
	})
	if err != nil {
		return errorResult(err), nil, nil
	}
	return envelopeResult(res.Envelope())
}

// calendarTool mirrors `tramites calendar --json`.
func calendarTool() Tool {
	const name = "dias_inhabiles"
	const description = `Lista los días inhábiles de un año y territorio desde los calendarios oficiales transcritos: cada festivo con el texto de su resolución, cada sábado y domingo bajo la regla semanal y, con dos territorios, cada conflicto del art. 30.6. Responde con el mismo JSON que "tramites calendar --json". Un año o territorio sin calendario transcrito devuelve calendar_missing: los días nunca se adivinan.`
	return Tool{
		Name:        name,
		Description: description,
		Register: func(s *sdk.Server) {
			sdk.AddTool(s, &sdk.Tool{Name: name, Description: description}, calendarHandler)
		},
	}
}

type calendarInput struct {
	Year  int      `json:"year" jsonschema:"año civil a listar, por ejemplo 2027"`
	Scope []string `json:"scope" jsonschema:"territorio o territorios: state, region:AN, region:AR, region:AS (con dos rige el art. 30.6)"`
}

func calendarHandler(_ context.Context, _ *sdk.CallToolRequest, in *calendarInput) (*sdk.CallToolResult, any, error) {
	res, err := app.Calendar(app.CalendarInput{Year: in.Year, Scopes: in.Scope})
	if err != nil {
		return errorResult(err), nil, nil
	}
	return envelopeResult(res.Envelope())
}

// dataStatusTool mirrors `tramites data status --json`. The download is
// deliberately absent: it writes, and it is a decision for the person
// (docs/ARRANQUE.md:364).
func dataStatusTool() Tool {
	const name = "estado_datos"
	const description = `Dice cuándo se tomó la instantánea local de datos oficiales, qué contiene y cuántos días tiene, y avisa cuando es antigua. Responde con el mismo JSON que "tramites data status --json". No descarga nada: la actualización la decide la persona con "tramites data update". Sin instantánea devuelve data_missing con la pista.`
	return Tool{
		Name:        name,
		Description: description,
		Register: func(s *sdk.Server) {
			sdk.AddTool(s, &sdk.Tool{Name: name, Description: description}, dataStatusHandler)
		},
	}
}

type dataStatusInput struct{}

func dataStatusHandler(_ context.Context, _ *sdk.CallToolRequest, _ *dataStatusInput) (*sdk.CallToolResult, any, error) {
	res, err := app.DataStatus(app.DataStatusInput{})
	if err != nil {
		return errorResult(err), nil, nil
	}
	return envelopeResult(res.Envelope())
}

// unitTool mirrors `tramites unit show --json`, and `unit tree --json` when the
// caller asks for the hierarchy.
func unitTool() Tool {
	const name = "ver_unidad"
	const description = `Devuelve una unidad orgánica del directorio DIR3 local por su identificador: nivel, administración, tipo de entidad, estado, alta oficial, NIF y sus unidades superior, principal y EDP, todo literal de la fuente. Con tree=true añade la jerarquía de la raíz a la unidad, marcando cualquier ancestro que no esté en la instantánea en vez de inventarlo. Responde con el mismo JSON que "tramites unit show --json" (o "tramites unit tree --json" con tree). Sin instantánea devuelve data_missing y con un identificador desconocido not_found, ambos con su pista.`
	return Tool{
		Name:        name,
		Description: description,
		Register: func(s *sdk.Server) {
			sdk.AddTool(s, &sdk.Tool{Name: name, Description: description}, unitHandler)
		},
	}
}

type unitInput struct {
	Dir3 string `json:"dir3" jsonschema:"identificador DIR3 de la unidad orgánica (C_ID_UD_ORGANICA), por ejemplo E03168302"`
	Tree bool   `json:"tree,omitempty" jsonschema:"true para añadir la jerarquía de la raíz a la unidad, como tramites unit tree"`
}

func unitHandler(_ context.Context, _ *sdk.CallToolRequest, in *unitInput) (*sdk.CallToolResult, any, error) {
	res, err := app.Unit(app.UnitInput{Dir3: in.Dir3, WithTree: in.Tree})
	if err != nil {
		return errorResult(err), nil, nil
	}
	return envelopeResult(res.Envelope())
}

// envelopeResult answers with the exact bytes `--json` serves: the envelope goes
// through internal/output, the same function the command uses.
func envelopeResult(env model.Envelope) (*sdk.CallToolResult, any, error) {
	var buf bytes.Buffer
	if err := output.Envelope(&buf, env); err != nil {
		return errorResult(err), nil, nil
	}
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: trimmed(buf.String())}}}, nil, nil
}

// errorResult answers a typed failure the way the command would: the error
// envelope of §6.3 as the content, marked as an error so the client does not
// mistake it for an answer.
func errorResult(err error) *sdk.CallToolResult {
	var typed errs.Error
	if !errors.As(err, &typed) {
		typed = errs.Internal(fmt.Sprintf("mcp: %v", err), "")
	}
	var buf bytes.Buffer
	if writeErr := output.ErrorEnvelope(&buf, typed); writeErr != nil {
		return &sdk.CallToolResult{
			IsError: true,
			Content: []sdk.Content{&sdk.TextContent{Text: typed.Error()}},
		}
	}
	return &sdk.CallToolResult{
		IsError: true,
		Content: []sdk.Content{&sdk.TextContent{Text: trimmed(buf.String())}},
	}
}

// trimmed drops the newline the command's writer adds: the envelope is the same
// value, and a tool result is one message, not a line of a terminal.
func trimmed(s string) string { return strings.TrimSuffix(s, "\n") }
