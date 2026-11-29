package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

type CSI_Sales struct {
	Scenario      string  `json:"scenario"`
	Market        string  `json:"market"`
	FromCurrency  string  `json:"from_currency"`
	NetSalesLocal float64 `json:"net_sales_local"`
	CalendarDate  *Date   `json:"calendar_date"`
	Product       string  `json:"product"`
	NetSalesUSD   float64 `json:"net_sales_usd,omitempty"`
	FxRateUsed    float64 `json:"fx_rate_used,omitempty"`
	FiscalPeriod  string  `json:"fiscal_period,omitempty"`
}

type Date struct {
	DateDay int64 `json:"dateday"`
	Month   int64 `json:"month"`
	Year    int64 `json:"year"`
}

type FxRate struct {
	Rate       float64
	RateType   string
	ToCurrency string
}

var scenarioToRateMap = map[string]string{
	"Actuals":  "Monthly2026",
	"Budget":   "Budget2026",
	"Sep Fcst": "Monthly2026",
	"Apr Fcst": "Monthly2026",
	"Dec Fcst": "Monthly2026",
}

func main() {
	salesPath, fxPath := "data/CSI_Sales.csv", "data/Global FX Rates.csv"
	if len(os.Args) == 3 {
		salesPath, fxPath = os.Args[1], os.Args[2]
	}
	csvFile, err := os.Open(salesPath)
	if err != nil {
		log.Fatal("Failed to open sales file: ", err)
	}
	defer csvFile.Close()
	reader := csv.NewReader(csvFile)
	header, err := reader.Read()
	if err != nil {
		log.Fatal("Failed to read header: ", err)
	}
	log.Printf("Skipped header: %v", header)
	var dates []Date
	var csi_sales []CSI_Sales
	var netsaleslocal float64
	for {
		line, err := reader.Read()
		if err == io.EOF {
			break
		} else if err != nil {
			log.Fatal(err)
		}
		date, err := ParseCalendarDateManual(line[4])
		if err != nil {
			log.Fatal(err)
		}
		dates = append(dates, date)
		netsaleslocal, err = strconv.ParseFloat(line[3], 64)
		if err != nil {
			log.Fatal(err)
		}
		csi_sales = append(csi_sales, CSI_Sales{
			Scenario:      line[0],
			Market:        line[1],
			FromCurrency:  line[2],
			NetSalesLocal: netsaleslocal,
			CalendarDate:  &date,
			Product:       line[5],
		})
	}
	fxFile, err := os.Open(fxPath)
	if err != nil {
		log.Fatal("Failed to open FX rates file: ", err)
	}
	defer fxFile.Close()

	fxReader := csv.NewReader(fxFile)
	_, _ = fxReader.Read() // skip header
	fxMap := make(map[string]FxRate)
	for {
		rec, err := fxReader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			log.Fatal(err)
		}
		rate, _ := strconv.ParseFloat(rec[0], 64)
		fromCur := rec[1]
		toCur := rec[2]
		period := rec[3]
		rateType := rec[4]
		key := fmt.Sprintf("%s_%s_%s_%s", fromCur, toCur, period, rateType)
		fxMap[key] = FxRate{
			Rate:       rate,
			RateType:   rateType,
			ToCurrency: toCur,
		}
	}
	for i := range csi_sales {
		rateType := scenarioToRateMap[csi_sales[i].Scenario]
		if rateType == "" {
			rateType = "Budget2026"
		}
		if csi_sales[i].CalendarDate == nil {
			continue
		}
		d := csi_sales[i].CalendarDate
		period := getFiscalPeriod(d.Year, d.Month)
		key := fmt.Sprintf("%s_USD_%s_%s", csi_sales[i].FromCurrency, period, rateType)
		if fx, ok := fxMap[key]; ok {
			csi_sales[i].FxRateUsed = fx.Rate
			csi_sales[i].NetSalesUSD = csi_sales[i].NetSalesLocal * fx.Rate
			csi_sales[i].FiscalPeriod = period
		} else {
			log.Printf("No FX rate found for key: %s", key)
		}
	}
	resJson, err := json.MarshalIndent(csi_sales[:min(len(csi_sales), 2)], "", "  ")
	if err != nil {
		log.Fatal("Failed to marshal JSON: ", err)
	}
	fmt.Println(string(resJson))
}

func ParseCalendarDateManual(s string) (Date, error) {
	parts := strings.Split(s, "-")
	if len(parts) != 3 {
		return Date{}, fmt.Errorf("expected 3 parts separated by -, got %d", len(parts))
	}

	day, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || day < 1 || day > 31 {
		return Date{}, fmt.Errorf("invalid day: %q", parts[0])
	}

	monthStr := strings.ToLower(parts[1])
	monthMap := map[string]int64{
		"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
		"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
	}
	month, ok := monthMap[monthStr]
	if !ok {
		return Date{}, fmt.Errorf("invalid month: %q", parts[1])
	}

	year, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return Date{}, fmt.Errorf("invalid year: %q", parts[2])
	}

	if year < 100 {
		year += 2000
	}

	return Date{
		DateDay: day,
		Month:   month,
		Year:    year,
	}, nil
}

func getFiscalPeriod(year, month int64) string {
	var fy int64
	var fp int64

	if month >= 7 {
		fy = year + 1
		fp = month - 6
	} else {
		fy = year
		fp = month + 6
	}
	return fmt.Sprintf("%d%03d", fy, fp)
}
