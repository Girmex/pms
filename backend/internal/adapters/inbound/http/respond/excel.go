package respond

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

type ExcelSheet struct {
	Name    string
	Headers []string
	Rows    [][]interface{}
}

func IsAmharicRequest(r *http.Request) bool {
	lang := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang")))
	return lang == "am" || lang == "amharic" || lang == "am-et"
}

var excelAmharicLabels = map[string]string{
	// Sheet names & metrics
	"Summary":           "ማጠቃለያ",
	"Daily Breakdown":   "ዕለታዊ ዝርዝር",
	"Projects":          "ፕሮጀክቶች",
	"Tasks":             "ተግባራት",
	"Invoices":          "ደረሰኞች",
	"Payments":          "ክፍያዎች",
	"Estimates":         "ግምቶች",
	"Products":          "ምርቶች",
	"Expenses":          "ወጪዎች",
	"Clients":           "ደንበኞች",
	"Team Members":      "የቡድን አባላት",
	"Leads":             "ሊዶች",
	"Contact Messages":  "የመገኛ መልእክቶች",
	"Attendance":        "መገኘት",
	"Leaves":            "ፈቃዶች",
	"Timesheet":         "የሰዓት ሉህ",
	"Meetings":          "ስብሰባዎች",
	"ToDo":              "የሚሠሩ ነገሮች",
	"Broadcast Mail":    "ብሮድካስት ኢሜይል",
	"Total Income":      "ጠቅላላ ገቢ",
	"Total Expenses":    "ጠቅላላ ወጪ",
	"Net Profit":        "የተጣራ ትርፍ",
	"Period":            "ጊዜ",
	"Metric":            "መለኪያ",
	// Columns
	"ID":                "መለያ",
	"Title":             "ርዕስ",
	"Description":       "መግለጫ",
	"Project":           "ፕሮጀክት",
	"Task":              "ተግባር",
	"Client":            "ደንበኛ",
	"User":              "ተጠቃሚ",
	"Member":            "አባል",
	"Host":              "አስተናጋጅ",
	"Company":           "ኩባንያ",
	"Name":              "ስም",
	"Email":             "ኢሜይል",
	"Phone":             "ስልክ",
	"Mobile":            "ሞባይል",
	"Role":              "ሚና",
	"Status":            "ሁኔታ",
	"Priority":          "ቅድሚያ",
	"Category":          "ምድብ",
	"Unit":              "መለኪያ",
	"Internal Cost":     "የውስጥ ወጪ",
	"Client Rate":       "የደንበኛ ዋጋ",
	"Price":             "ዋጋ",
	"Amount":            "መጠን",
	"Paid Amount":       "የተከፈለ መጠን",
	"Balance Due":       "ቀሪ ክፍያ",
	"Total":             "ጠቅላላ",
	"Estimated Profit":  "ግምታዊ ትርፍ",
	"Margin (%)":        "ትርፍ (%)",
	"Method":            "ዘዴ",
	"Date":              "ቀን",
	"Start Date":        "የመጀመሪያ ቀን",
	"End Date":          "የመጨረጫ ቀን",
	"Due Date":          "የመጨረሻ ቀን",
	"Invoice ID":        "የደረሰኝ መለያ",
	"Estimate ID":       "የግምት መለያ",
	"Invoice Date":      "የደረሰኝ ቀን",
	"Payment Date":      "የክፍያ ቀን",
	"Payment Method":    "የክፍያ ዘዴ",
	"Check In":          "መግቢያ",
	"Check Out":         "መውጫ",
	"Starting Time":     "መጀመሪያ ሰዓት",
	"Ending Time":       "መጨረሻ ሰዓት",
	"Total Time":        "ጠቅላላ ጊዜ",
	"Duration (mins)":   "ቆይታ (ደቂቃ)",
	"Days":              "ቀናት",
	"Reason":            "ምክንያት",
	"Note":              "ማስታወሻ",
	"Admin Note":        "የአስተዳዳሪ ማስታወሻ",
	"Source":            "ምንጭ",
	"Value":             "ዋጋ",
	"Assigned To":       "የተመደበለት",
	"Requested Service": "የተጠየቀ አገልግሎት",
	"Location":          "አድራሻ",
	"Budget":            "በጀት",
	"Message":           "መልእክት",
	"Lead ID":           "የሊድ መለያ",
	"Completed Tasks":   "የተጠናቀቁ ተግባራት",
	"Total Tasks":       "ጠቅላላ ተግባራት",
	"Projects Count":    "የፕሮጀክቶች ብዛት",
	"Tasks Count":       "የተግባራት ብዛት",
	"Subject":           "ርዕስ",
	"Recipients":        "ተቀባዮች",
	"Sent By":           "የላከው",
	"Created":           "ተፈጥሯል",
	"Income":            "ገቢ",
	"Expenses_col":      "ወጪዎች",
	"Profit":            "ትርፍ",
	// Status & Category values
	"Pending":     "በመጠባበቅ ላይ",
	"Approved":    "ጸድቋል",
	"Rejected":    "ውድቅ ተደርጓል",
	"Paid":        "ተከፍሏል",
	"Due":         "ክፍያ ይቀራል",
	"Partial":     "በከፊል የተከፈለ",
	"Overdue":     "ጊዜው ያለፈበት",
	"Draft":       "ረቂቅ",
	"Sent":        "ተልኳል",
	"Received":    "ደርሷል",
	"Accepted":    "ተቀባይነት አግኝቷል",
	"Running":     "በሂደት ላይ",
	"Scheduled":   "ታቅዷል",
	"Completed":   "ተጠናቅቋል",
	"Active":      "ንቁ",
	"Inactive":    "የቦዘነ",
	"Unread":      "ያልተነበበ",
	"Read":        "የተነበበ",
	"Replied":     "ምላሽ የተሰጠ",
	"Archived":    "የተቀመጠ",
	"New":         "አዲስ",
	"Qualified":   "ብቁ",
	"Discussion":  "በውይይት ላይ",
	"Won":         "አሸናፊ",
	"Lost":        "ያልተሳካ",
	"Finished":    "ተጠናቅቋል",
	"Today":       "ዛሬ",
	"Left":        "ቀሪ",
	"Material":    "ቁሳቁስ",
	"Labor":       "የሰው ኃይል",
	"Equipment":   "መሳሪያ",
	"Subcontractor": "ንዑስ ተቋራጭ",
	"Transport":   "ትራንስፖርት",
	"Permit":      "ፈቃድ",
	"Other":       "ሌላ",
}

func TranslateExcel(isAm bool, label string) string {
	if !isAm || label == "" {
		return label
	}
	if v, ok := excelAmharicLabels[label]; ok {
		return v
	}
	// Try title-cased status match (e.g. "unread" -> "Unread")
	if len(label) > 1 {
		titled := strings.ToUpper(label[:1]) + strings.ToLower(label[1:])
		if v, ok := excelAmharicLabels[titled]; ok {
			return v
		}
	}
	return label
}

func sanitizeSheetName(name string) string {
	replacer := strings.NewReplacer("\\", "-", "/", "-", "*", "", "?", "", ":", "-", "[", "(", "]", ")")
	clean := strings.TrimSpace(replacer.Replace(name))
	if clean == "" {
		return "Sheet1"
	}
	runes := []rune(clean)
	if len(runes) > 31 {
		clean = string(runes[:31])
	}
	return clean
}

func WriteExcel(w http.ResponseWriter, r *http.Request, filename string, sheets ...ExcelSheet) {
	isAm := IsAmharicRequest(r)
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Color: "#FFFFFF",
			Size:  11,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#0F172A"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Vertical:   "center",
			Horizontal: "left",
		},
	})

	for idx, s := range sheets {
		sheetTitle := sanitizeSheetName(TranslateExcel(isAm, s.Name))
		if idx == 0 {
			defaultName := f.GetSheetName(0)
			if defaultName != sheetTitle {
				_ = f.SetSheetName(defaultName, sheetTitle)
			}
		} else {
			_, _ = f.NewSheet(sheetTitle)
		}

		colWidths := make([]int, len(s.Headers))
		for cIdx, h := range s.Headers {
			translated := TranslateExcel(isAm, h)
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, 1)
			_ = f.SetCellValue(sheetTitle, cell, translated)
			_ = f.SetCellStyle(sheetTitle, cell, cell, headerStyle)
			wLen := utf8.RuneCountInString(translated) + 4
			if wLen > colWidths[cIdx] {
				colWidths[cIdx] = wLen
			}
		}
		_ = f.SetRowHeight(sheetTitle, 1, 24)

		for rIdx, row := range s.Rows {
			for cIdx, val := range row {
				if cIdx >= len(colWidths) {
					break
				}
				cell, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+2)
				if strVal, ok := val.(string); ok {
					translatedVal := TranslateExcel(isAm, strVal)
					_ = f.SetCellValue(sheetTitle, cell, translatedVal)
					wLen := utf8.RuneCountInString(translatedVal) + 3
					if wLen > colWidths[cIdx] {
						colWidths[cIdx] = wLen
					}
				} else {
					_ = f.SetCellValue(sheetTitle, cell, val)
					wLen := utf8.RuneCountInString(fmt.Sprint(val)) + 3
					if wLen > colWidths[cIdx] {
						colWidths[cIdx] = wLen
					}
				}
			}
		}

		for cIdx, width := range colWidths {
			if width < 12 {
				width = 12
			}
			if width > 48 {
				width = 48
			}
			colName, _ := excelize.ColumnNumberToName(cIdx + 1)
			_ = f.SetColWidth(sheetTitle, colName, colName, float64(width))
		}

		_ = f.SetPanes(sheetTitle, &excelize.Panes{
			Freeze:      true,
			Split:       true,
			XSplit:      0,
			YSplit:      1,
			TopLeftCell: "A2",
			ActivePane:  "bottomLeft",
		})
	}

	if !strings.HasSuffix(strings.ToLower(filename), ".xlsx") {
		filename += ".xlsx"
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to generate Excel workbook")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}
