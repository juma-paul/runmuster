package main

import "testing"

func TestEstimateCost(t *testing.T) {
	subtests := []struct {
		name      string
		inputSize int
		want      int
	}{
		{
			"zero input",
			0,
			12,
		},
		{
			"small job",
			100,
			112,
		},
		{
			"larger job",
			500,
			512,
		},
		{
			"maximum input",
			1024,
			1036,
		},
	}

	for _, tt := range subtests {
		t.Run(tt.name, func(t *testing.T) {
			job := Job{InputSize: tt.inputSize}

			got := estimateCost(job)

			if got != tt.want {
				t.Errorf("estimateCost(%+v) = %d; want %d", job, got, tt.want)
			}
		})
	}
}

func TestParseJob(t *testing.T) {
	subtests := []struct {
		name    string
		args    []string
		want    Job
		wantErr bool
	}{
		{
			"valid",
			[]string{"100"},
			Job{InputSize: 100},
			false,
		},
		{
			"minimum",
			[]string{"0"},
			Job{},
			false,
		},
		{
			"maximum",
			[]string{"1024"},
			Job{InputSize: 1024},
			false,
		},
		{
			"missing",
			nil,
			Job{},
			true,
		},
		{
			"extra",
			[]string{"100", "200"},
			Job{},
			true,
		},
		{"non-numeric",
			[]string{"banana"},
			Job{},
			true,
		},
		{"decimal",
			[]string{"10.5"},
			Job{},
			true,
		},
		{"negative",
			[]string{"-1"},
			Job{},
			true,
		},
		{"too large",
			[]string{"1025"},
			Job{},
			true,
		},
	}

	for _, tt := range subtests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseJob(tt.args)

			if (err != nil) != tt.wantErr {
				t.Fatalf("parseJob(%v): unexpected error result: %v", tt.args, err)
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("got %+v; want %+v", got, tt.want)
			}
		})
	}
}
