package main

import (
	"encoding/csv"
	"fmt"
	"github.com/hosnyabbas/cdmas-h/internal/metrics"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"image/color"
	"os"
	"strconv"
	"time"
)

func main() {

	file := "experiments/cdmas-h-ablation.csv"

	f, err := os.Open(file)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer f.Close()

	reader := csv.NewReader(f)

	rows, err := reader.ReadAll()

	if err != nil {
		fmt.Println(err)
		return
	}

	data := make(map[string][]float64)

	for _, row := range rows[1:] {

		if len(row) < 3 {
			continue
		}

		a, err1 := strconv.ParseFloat(row[1], 64)
		b, err2 := strconv.ParseFloat(row[2], 64)

		if err1 != nil {
			d, err := time.ParseDuration(row[1])
			if err == nil {
				a = d.Seconds()
			}
		}

		if err2 != nil {
			d, err := time.ParseDuration(row[2])
			if err == nil {
				b = d.Seconds()
			}
		}

		data[row[0]] = []float64{
			a,
			b,
		}
	}

	fmt.Println("Loaded metrics:")
	for k := range data {
		fmt.Println("-", k)
	}

	fmt.Println("Plot generation stage ready")

	_ = metrics.ExperimentSummary{}

	success := data["Success Rate"]
	repair := data["Repair Rate"]

	generateReliabilityPlot(
		success,
		repair,
	)

	generateLatencyPlot(data)

}

func generateReliabilityPlot(
	success []float64,
	repair []float64,
) {

	p := plot.New()

	p.Title.Text = "Effect of TRE on CDMAS-H Reliability"
	p.Y.Label.Text = "Performance (%)"

	p.Y.Min = 0
	p.Y.Max = 100

	values := plotter.Values{
		success[0], // Success Rate LLM-only
		success[1], // Success Rate LLM+TRE
		repair[0],  // Repair Rate LLM-only
		repair[1],  // Repair Rate LLM+TRE
	}

	bars, err := plotter.NewBarChart(
		values,
		vg.Points(25),
	)

	if err != nil {
		panic(err)
	}

	bars.Color = color.RGBA{
		R: 80,
		G: 140,
		B: 220,
		A: 255,
	}

	bars.LineStyle.Color = color.Black

	p.Add(bars)

	labelPoints := plotter.XYLabels{
		XYs: plotter.XYs{
	{X: -0.10, Y: success[0] + 3},
	{X: 0.85, Y: success[1] + 3},
	{X: 1.85, Y: repair[0] + 3},
	{X: 2.85, Y: repair[1] + 3},
},
		Labels: []string{
			"43.33%",
			"83.33%",
			"0.00%",
			"96.67%",
		},
	}

	barLabels, err := plotter.NewLabels(labelPoints)

	if err != nil {
		panic(err)
	}

	p.Add(barLabels)

	p.NominalX(
		"Success\nLLM-only",
		"Success\nLLM+TRE",
		"Repair\nLLM-only",
		"Repair\nLLM+TRE",
	)

	// Add legend entries using dummy bars
	llmLegend, err := plotter.NewBarChart(
		plotter.Values{0},
		vg.Points(25),
	)

	if err != nil {
		panic(err)
	}

	treLegend, err := plotter.NewBarChart(
		plotter.Values{0},
		vg.Points(25),
	)

	if err != nil {
		panic(err)
	}

	llmLegend.Color = color.RGBA{
		R: 120,
		G: 120,
		B: 120,
		A: 255,
	}

	treLegend.Color = color.RGBA{
		R: 80,
		G: 140,
		B: 220,
		A: 255,
	}

	p.Legend.Top = true
	p.Legend.Left = true

	p.Legend.Add(
		"LLM-only",
		llmLegend,
	)

	p.Legend.Add(
		"LLM+TRE",
		treLegend,
	)

	err = p.Save(
		6*vg.Inch,
		4.5*vg.Inch,
		"experiments/figures/reliability.png",
	)

	if err != nil {
		panic(err)
	}

	fmt.Println(
		"Generated reliability.png",
	)
}

func generateLatencyPlot(
	data map[string][]float64,
) {

	p := plot.New()

	p.Title.Text = "Latency Overhead of TRE in CDMAS-H"
	p.Y.Label.Text = "Latency (seconds)"

	metrics := []string{
		"LLM Latency",
		"Blockchain Latency",
		"Hierarchy Latency",
		"Total Latency",
	}

	valuesLLM := plotter.Values{}
	valuesTRE := plotter.Values{}

	for _, metric := range metrics {

		values := data[metric]

		if len(values) != 2 {
			continue
		}

		valuesLLM = append(
			valuesLLM,
			values[0],
		)

		valuesTRE = append(
			valuesTRE,
			values[1],
		)
	}

	llmBars, err := plotter.NewBarChart(
		valuesLLM,
		vg.Points(18),
	)

	if err != nil {
		panic(err)
	}

	treBars, err := plotter.NewBarChart(
		valuesTRE,
		vg.Points(18),
	)

	if err != nil {
		panic(err)
	}

	// group bars
	llmBars.Offset = -vg.Points(9)
	treBars.Offset = vg.Points(9)

	llmBars.Color = color.RGBA{
		R: 120,
		G: 120,
		B: 120,
		A: 255,
	}

	treBars.Color = color.RGBA{
		R: 80,
		G: 140,
		B: 220,
		A: 255,
	}

	llmBars.LineStyle.Color = color.Black
	treBars.LineStyle.Color = color.Black

	p.Add(
		llmBars,
		treBars,
	)

	p.NominalX(
		"LLM",
		"Blockchain",
		"Hierarchy",
		"Total",
	)


	// -------------------------------
	// Value labels above bars
	// -------------------------------

	labelPoints := plotter.XYLabels{
	XYs: plotter.XYs{

		// LLM Latency
		{X: -0.20, Y: valuesLLM[0] + 0.25},
		{X:  0.04, Y: valuesTRE[0] + 0.25},

		// Blockchain
		{X: 0.75, Y: valuesLLM[1] + 0.08},
		{X: 1.04, Y: valuesTRE[1] + 0.08},

		// Hierarchy
		{X: 1.70, Y: valuesLLM[2] + 0.0002},
		{X: 2.04, Y: valuesTRE[2] + 0.0002},

		// Total
		{X: 2.80, Y: valuesLLM[3] + 0.25},
		{X: 3.04, Y: valuesTRE[3] + 0.25},
	},

	Labels: []string{

		fmt.Sprintf("%.2fs", valuesLLM[0]),
		fmt.Sprintf("%.2fs", valuesTRE[0]),

		fmt.Sprintf("%.2fs", valuesLLM[1]),
		fmt.Sprintf("%.2fs", valuesTRE[1]),

		fmt.Sprintf("%.2fms", valuesLLM[2]*1000),
		fmt.Sprintf("%.2fms", valuesTRE[2]*1000),

		fmt.Sprintf("%.2fs", valuesLLM[3]),
		fmt.Sprintf("%.2fs", valuesTRE[3]),
	},
}


	labels, err := plotter.NewLabels(
	labelPoints,
)

if err != nil {
	panic(err)
}




	p.Add(labels)


	// -------------------------------
	// Legend
	// -------------------------------

	p.Legend.Top = true
	p.Legend.Left = true

	p.Legend.Add(
		"LLM-only",
		llmBars,
	)

	p.Legend.Add(
		"LLM+TRE",
		treBars,
	)


	err = p.Save(
		6*vg.Inch,
		4.5*vg.Inch,
		"experiments/figures/latency_comparison.png",
	)

	if err != nil {
		panic(err)
	}

	fmt.Println(
		"Generated latency_comparison.png",
	)
}