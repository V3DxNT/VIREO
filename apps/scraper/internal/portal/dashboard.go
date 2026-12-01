package portal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type DashboardData struct {
	USN      string    `json:"usn"`
	Name     string    `json:"name"`
	Subjects []Subject `json:"subjects"`
}

type Subject struct {
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	Attendance    float64 `json:"attendance"`
	CIE           float64 `json:"cie"`
	AttendanceURL string  `json:"-"`
	CIEURL        string  `json:"-"`
}

var (
	columnsRegex = regexp.MustCompile(
		`columns\s*:\s*(\[\s*(?:\[[^\[\]]*\]\s*,?\s*)*\])`,
	)

	trailingCommaRegex = regexp.MustCompile(`,\s*\]`)
)

func parseChart(script string) (map[string]float64, error) {
	matches := columnsRegex.FindStringSubmatch(script)

	if len(matches) < 2 {
		return nil, fmt.Errorf("chart columns not found")
	}

	columns := trailingCommaRegex.ReplaceAllString(
		matches[1], "]",
	)

	var rows [][]json.RawMessage

	if err := json.Unmarshal([]byte(columns), &rows); err != nil {
		return nil, fmt.Errorf("failed to decode chart: %w", err)
	}

	values := make(map[string]float64, len(rows))

	for _, row := range rows {
		if len(row) != 2 {
			return nil, fmt.Errorf("invalid chart row")
		}

		var code string
		var value float64

		if err := json.Unmarshal(row[0], &code); err != nil {
			return nil, fmt.Errorf("invalid subject code: %w", err)
		}

		if err := json.Unmarshal(row[1], &value); err != nil {
			return nil, fmt.Errorf("invalid chart value: %w", err)
		}

		code = strings.TrimSpace(code)

		if code == "" || string(row[1]) == "null" {
			return nil, fmt.Errorf("missing chart data")
		}

		if _, exists := values[code]; exists {
			return nil, fmt.Errorf("duplicate subject: %s", code)
		}

		values[code] = value
	}

	return values, nil
}

func parseSubjects(
	document *goquery.Document,
	attendanceMap map[string]float64,
	cieMap map[string]float64,
) ([]Subject, error) {
	studentSubject := document.Find(
		`.cn-att-cie table.cn-pay-table tbody tr`,
	)

	if studentSubject.Length() == 0 {
		return nil, fmt.Errorf("no subjects found")
	}

	subjects := make([]Subject, 0, studentSubject.Length())

	for i := 0; i < studentSubject.Length(); i++ {
		cells := studentSubject.Eq(i).Find("td")

		if cells.Length() < 2 {
			return nil, fmt.Errorf("invalid subject row: %d", i)
		}

		code := strings.TrimSpace(cells.Eq(0).Text())
		name := strings.TrimSpace(cells.Eq(1).Text())

		if code == "" || name == "" {
			return nil, fmt.Errorf("missing subject details")
		}

		attendance, exists := attendanceMap[code]
		if !exists {
			return nil, fmt.Errorf("attendance missing for %s", code)
		}

		if attendance < 0 || attendance > 100 {
			return nil, fmt.Errorf("invalid attendance for %s", code)
		}

		cie, exists := cieMap[code]
		if !exists {
			return nil, fmt.Errorf("CIE missing for %s", code)
		}

		eachSubject := Subject{
			Code:       code,
			Name:       name,
			Attendance: attendance,
			CIE:        cie,
		}

		subjects = append(subjects, eachSubject)
	}

	return subjects, nil
}

func ParseDashboardPage(db *Dashboard) (*DashboardData, error) {
	document, err := goquery.NewDocumentFromReader(
		bytes.NewReader(db.DashboardBytes),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to parse dashboard: %w", err)
	}

	studentName := strings.TrimSpace(
		document.Find(`.cn-stu-data1 h3`).Text(),
	)

	studentUSN := strings.TrimSpace(
		document.Find(`.cn-stu-data1 h2`).Text(),
	)

	if studentName == "" || studentUSN == "" {
		return nil, fmt.Errorf("student details not found")
	}

	var cieScript string
	var attendanceScript string

	document.Find(`.cn-cie-stat script`).Each(
		func(i int, s *goquery.Selection) {
			script := s.Text()

			if strings.Contains(script, "#barPadding") {
				cieScript = script
			}

			if strings.Contains(script, "#gaugeTypeMulti") {
				attendanceScript = script
			}
		},
	)

	if cieScript == "" || attendanceScript == "" {
		return nil, fmt.Errorf("dashboard chart scripts not found")
	}

	attendanceMap, err := parseChart(attendanceScript)
	if err != nil {
		return nil, fmt.Errorf("attendance parsing failed: %w", err)
	}

	cieMap, err := parseChart(cieScript)
	if err != nil {
		return nil, fmt.Errorf("CIE parsing failed: %w", err)
	}

	subjects, err := parseSubjects(document, attendanceMap, cieMap)
	if err != nil {
		return nil, fmt.Errorf("subject parsing failed: %w", err)
	}

	return &DashboardData{
		USN:      studentUSN,
		Name:     studentName,
		Subjects: subjects,
	}, nil
}
