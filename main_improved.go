package main

import (
	"strings"
	"sort"
	"math"
)

// ===== NEW TYPES FOR ADVANCED ANALYSIS =====

type CausalRelation struct {
	Cause     string
	Effect    string
	Connector string
	Strength  float64
}

type SentenceRelation struct {
	Sentence1    int
	Sentence2    int
	RelationType string
	Weight       float64
}

// ===== ADVANCED ANALYSIS METHODS =====

// AnalyzeCausalRelations detects cause-effect relationships
func (ta *TextAnalyzer) AnalyzeCausalRelations(sentences []string) []CausalRelation {
	causalKeywords := map[string]string{
		"because":      "causal",
		"causes":       "causal",
		"leads to":     "effect",
		"results in":   "effect",
		"due to":       "causal",
		"therefore":    "effect",
		"consequently": "effect",
		"thus":         "effect",
	}

	relations := []CausalRelation{}

	for _, sentence := range sentences {
		sentLower := strings.ToLower(sentence)

		for keyword := range causalKeywords {
			if strings.Contains(sentLower, keyword) {
				parts := strings.Split(sentLower, keyword)
				if len(parts) >= 2 {
					cause := strings.TrimSpace(parts[0])
					effect := strings.TrimSpace(parts[1])

					if len(cause) > 50 {
						cause = cause[len(cause)-50:]
					}
					if len(effect) > 50 {
						effect = effect[:50]
					}

					strength := 0.8
					if strings.Contains(keyword, "because") || strings.Contains(keyword, "due to") {
						strength = 0.9
					}

					relations = append(relations, CausalRelation{
						Cause:     cause,
						Effect:    effect,
						Connector: keyword,
						Strength:  strength,
					})
				}
			}
		}
	}

	return relations
}

// DetectSentenceRelations finds relationships between consecutive sentences
func (ta *TextAnalyzer) DetectSentenceRelations(sentences []string) []SentenceRelation {
	relations := []SentenceRelation{}

	for i := 0; i < len(sentences)-1; i++ {
		sent1Lower := strings.ToLower(sentences[i])
		sent2Lower := strings.ToLower(sentences[i+1])

		causalWords := []string{"therefore", "consequently", "thus", "so", "as a result"}
		supportingWords := []string{"moreover", "furthermore", "additionally", "also", "in addition"}
		contrastWords := []string{"however", "but", "yet", "nevertheless", "although"}

		isCausal := false
		for _, word := range causalWords {
			if strings.Contains(sent2Lower, word) {
				isCausal = true
				break
			}
		}

		isSupporting := false
		for _, word := range supportingWords {
			if strings.Contains(sent2Lower, word) {
				isSupporting = true
				break
			}
		}

		isContrasting := false
		for _, word := range contrastWords {
			if strings.Contains(sent2Lower, word) {
				isContrasting = true
				break
			}
		}

		relType := "sequential"
		weight := 0.3

		if isCausal {
			relType = "causal"
			weight = 0.9
		} else if isSupporting {
			relType = "supporting"
			weight = 0.7
		} else if isContrasting {
			relType = "contrasting"
			weight = 0.8
		}

		words1 := strings.Fields(sent1Lower)
		words2 := strings.Fields(sent2Lower)
		overlap := 0
		for _, w1 := range words1 {
			for _, w2 := range words2 {
				if w1 == w2 && len(w1) > 4 {
					overlap++
				}
			}
		}

		if overlap > 2 {
			weight *= 1.2
		}

		if weight > 1.0 {
			weight = 1.0
		}

		relations = append(relations, SentenceRelation{
			Sentence1:    i,
			Sentence2:    i + 1,
			RelationType: relType,
			Weight:       weight,
		})
	}

	return relations
}

// GenerateContextualSummary uses sentence relationships for better summarization
func (se *SummaryEngine) GenerateContextualSummary(text string) string {
	sentences := strings.Split(text, ". ")
	if len(sentences) < 2 {
		return text
	}

	relations := se.Analyzer.DetectSentenceRelations(sentences)

	scored := se.ScoreSentences(text)

	for _, rel := range relations {
		if rel.RelationType == "causal" || rel.RelationType == "supporting" {
			if rel.Sentence1 < len(scored) {
				scored[rel.Sentence1].Score *= (1.0 + rel.Weight*0.3)
			}
			if rel.Sentence2 < len(scored) {
				scored[rel.Sentence2].Score *= (1.0 + rel.Weight*0.2)
			}
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	targetCount := int(math.Ceil(float64(len(scored)) * (1.0 - se.CompressionRatio)))
	if targetCount < 1 {
		targetCount = 1
	}

	selected := scored[:targetCount]

	sort.Slice(selected, func(i, j int) bool {
		return selected[i].Index < selected[j].Index
	})

	humanized := []string{}
	for _, s := range selected {
		h := se.HumanizeSentence(s.Content)
		humanized = append(humanized, h)
	}

	return se.CombineWithConnectors(humanized)
}

// ExtractThemesAndTopics groups sentences by main topics
func (se *SummaryEngine) ExtractThemesAndTopics(text string) map[string][]string {
	themes := make(map[string][]string)
	concepts := se.Analyzer.ExtractConcepts(text)
	sentences := strings.Split(text, ". ")

	topConcepts := []string{}
	for i, c := range concepts {
		if i < 5 {
			topConcepts = append(topConcepts, c.Name)
		}
	}

	for _, sentence := range sentences {
		sentLower := strings.ToLower(sentence)
		for _, concept := range topConcepts {
			if strings.Contains(sentLower, concept) {
				themes[concept] = append(themes[concept], sentence)
				break
			}
		}
	}

	return themes
}

// RefineSummary improves readability of generated summary
func (se *SummaryEngine) RefineSummary(summary string) string {
	refined := summary

	fixedWords := map[string]string{
		"  ":  " ",
		" . ": ".",
		" , ": ",",
		"( ": "(",
		" )": ")",
	}

	for old, new := range fixedWords {
		refined = strings.ReplaceAll(refined, old, new)
	}

	return strings.TrimSpace(refined)
}
