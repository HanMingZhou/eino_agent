package financial

import (
	"context"
	"testing"
)

func Test_Yahoo(t *testing.T) {
	tool := &YahooMarketAnalysisTool{}
	analyze, err := tool.Analyze(context.Background(), &YahooMarketAnalysisRequest{Query: "Analyze the current US stock market trend"})
	if err != nil {
		t.Error(err)
	}
	t.Log(analyze.Analysis)
}
