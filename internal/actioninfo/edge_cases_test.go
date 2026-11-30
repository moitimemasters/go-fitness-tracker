package actioninfo_test

import (
	"bytes"
	"errors"
	"io"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Yandex-Practicum/tracker/internal/actioninfo"
	"github.com/Yandex-Practicum/tracker/internal/daysteps"
	"github.com/Yandex-Practicum/tracker/internal/trainings"
)

var (
	_ actioninfo.DataParser = (*daysteps.DaySteps)(nil)
	_ actioninfo.DataParser = (*trainings.Training)(nil)
)

type failingParser struct {
	current  string
	parsed   []string
	reported []string
}

func (p *failingParser) Parse(data string) error {
	p.parsed = append(p.parsed, data)
	if data == "bad parse" {
		return errors.New("parse failure")
	}
	p.current = data
	return nil
}

func (p *failingParser) ActionInfo() (string, error) {
	p.reported = append(p.reported, p.current)
	if p.current == "bad report" {
		return "partial report", errors.New("report failure")
	}
	return "ok:" + p.current, nil
}

func TestInfoContinuesAfterBothErrors(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	originalStdout := os.Stdout
	originalLogWriter := log.Writer()
	var logs bytes.Buffer
	os.Stdout = writer
	log.SetOutput(&logs)
	t.Cleanup(func() {
		os.Stdout = originalStdout
		log.SetOutput(originalLogWriter)
		reader.Close()
		writer.Close()
	})
	parser := &failingParser{}
	dataset := []string{"first", "bad parse", "bad report", "last"}
	actioninfo.Info(dataset, parser)
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != "ok:first\nok:last\n" {
		t.Fatalf("неверный вывод: %q", output)
	}
	if !reflect.DeepEqual(parser.parsed, dataset) || !reflect.DeepEqual(parser.reported, []string{"first", "bad report", "last"}) {
		t.Fatalf("неверная последовательность: Parse %v, ActionInfo %v", parser.parsed, parser.reported)
	}
	for _, message := range []string{"parse failure", "report failure"} {
		if !strings.Contains(logs.String(), message) {
			t.Fatalf("ошибка %q не залогирована: %s", message, logs.String())
		}
	}
}
