package financial

import (
	"context"
	"testing"
)

func Test_Cls(t *testing.T) {
	cls := &ClsMarketAnalysisTool{}
	analyze, err := cls.Analyze(context.Background(), &ClsMarketAnalysisRequest{Query: "Analyze the current US stock market trend"})
	if err != nil {
		t.Error(err)
	}
	t.Log(analyze.Analysis)
}
