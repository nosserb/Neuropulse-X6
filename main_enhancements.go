package main

import (
	"fmt"
	"math"
	"strings"
)

// ======================================================================
// ENHANCEMENT: Advanced Sentence Scoring
// ======================================================================

// AdvancedSentenceScorer provides intelligent sentence scoring
type AdvancedSentenceScorer struct {
	analyzer *TextAnalyzer
	engine   *SummaryEngine
}

// NewAdvancedSentenceScorer creates a new scorer
func NewAdvancedSentenceScorer(analyzer *TextAnalyzer, engine *SummaryEngine) *AdvancedSentenceScorer {
	return &AdvancedSentenceScorer{
		analyzer: analyzer,
		engine:   engine,
	}
}

// ComputeAdvancedScore calculates a multi-factor sentence score
func (ass *AdvancedSentenceScorer) ComputeAdvancedScore(
	sentence string,
	index int,
	totalSentences int,
	textConcepts map[int]float64,
	sentiment *SentimentAnalysis,
) float64 {
	score := 0.0

	// Factor 1: Concept importance (40%)
	conceptScore := ass.computeConceptScore(sentence, textConcepts)
	score += 0.4 * conceptScore

	// Factor 2: Position in text (25%)
	// First and last sentences get boost
	positionScore := 1.0
	if index == 0 || index == totalSentences-1 {
		positionScore = 1.2
	} else {
		positionScore = 1.0 / (1.0 + float64(index)/float64(math.Max(1, float64(totalSentences)/3)))
	}
	score += 0.25 * positionScore

	// Factor 3: Sentiment match (20%)
	sentimentScore := ass.computeSentimentScore(sentence, sentiment)
	score += 0.2 * sentimentScore

	// Factor 4: Length normalization (15%)
	words := strings.Fields(sentence)
	lengthScore := 1.0 - math.Abs(float64(len(words)-15)/30.0)
	if lengthScore < 0 {
		lengthScore = 0
	}
	score += 0.15 * lengthScore

	// Normalization
	if score > 1.0 {
		score = 1.0
	}
	if score < 0 {
		score = 0
	}

	return score
}

// computeConceptScore calculates concept-based relevance
func (ass *AdvancedSentenceScorer) computeConceptScore(sentence string, textConcepts map[int]float64) float64 {
	conceptCount := 0
	totalWeight := 0.0

	for _, weight := range textConcepts {
		// Simple word matching (can be improved with NLP)
		totalWeight += weight
		conceptCount++
	}

	// Keyword density check
	for _, concept := range ass.analyzer.ExtractConcepts(sentence) {
		if concept.Importance > 0 {
			totalWeight += concept.Importance
		}
	}

	if conceptCount == 0 {
		return 0.5 // Default moderate score
	}

	return math.Min(1.0, totalWeight/float64(conceptCount))
}

// computeSentimentScore calculates sentiment alignment
func (ass *AdvancedSentenceScorer) computeSentimentScore(sentence string, docSentiment *SentimentAnalysis) float64 {
	sentenceSentiment := ass.analyzer.AnalyzeSentiments(sentence)

	// Matching polarity gets boost
	if sentenceSentiment.Polarity == docSentiment.Polarity {
		return 0.9
	}

	// Neutral sentences are always safe
	if sentenceSentiment.Polarity == "neutral" || docSentiment.Polarity == "neutral" {
		return 0.7
	}

	// Contrasting polarity gets penalty
	return 0.5
}

// ======================================================================
// ENHANCEMENT: Quality Metrics
// ======================================================================

// QualityMetrics provides quality assessment
type QualityMetrics struct {
	Coherence    float64 // 0-1: How well sentences flow together
	Completeness float64 // 0-1: How much content is retained
	Readability  float64 // 0-1: How easy to read
	Relevance    float64 // 0-1: How relevant to topic
	Overall      float64 // 0-1: Composite score
}

// ComputeQualityMetrics calculates quality of a summary
func ComputeQualityMetrics(original string, summary string, analyzer *TextAnalyzer) *QualityMetrics {
	metrics := &QualityMetrics{}

	// Coherence: word overlap between sentences
	sentences := strings.Split(summary, ".")
	if len(sentences) > 1 {
		overlap := 0.0
		for i := 0; i < len(sentences)-1; i++ {
			s1Words := strings.Fields(strings.ToLower(sentences[i]))
			s2Words := strings.Fields(strings.ToLower(sentences[i+1]))

			common := 0
			for _, w1 := range s1Words {
				for _, w2 := range s2Words {
					if w1 == w2 && len(w1) > 3 {
						common++
						break
					}
				}
			}
			if len(s1Words) > 0 {
				overlap += float64(common) / float64(len(s1Words))
			}
		}
		metrics.Coherence = math.Min(1.0, overlap/float64(len(sentences)-1))
	} else {
		metrics.Coherence = 0.5
	}

	// Completeness: ratio of summary to original
	metrics.Completeness = float64(len(summary)) / float64(len(original))
	if metrics.Completeness > 1.0 {
		metrics.Completeness = 1.0
	}

	// Readability: average sentence length
	avgLen := 0.0
	for _, sent := range sentences {
		avgLen += float64(len(strings.Fields(sent)))
	}
	if len(sentences) > 0 {
		avgLen /= float64(len(sentences))
	}
	// Optimal: 12-18 words per sentence
	metrics.Readability = 1.0 - math.Abs((avgLen-15.0)/15.0)
	if metrics.Readability < 0 {
		metrics.Readability = 0
	}

	// Relevance: concept preservation
	origConcepts := analyzer.ExtractConcepts(original)
	summConcepts := analyzer.ExtractConcepts(summary)

	preserved := 0
	for _, sc := range summConcepts {
		for _, oc := range origConcepts {
			if sc.Name == oc.Name {
				preserved++
				break
			}
		}
	}

	if len(origConcepts) > 0 {
		metrics.Relevance = float64(preserved) / float64(len(origConcepts))
	} else {
		metrics.Relevance = 0.5
	}

	// Overall: weighted average
	metrics.Overall = (metrics.Coherence*0.2 +
		metrics.Completeness*0.2 +
		metrics.Readability*0.25 +
		metrics.Relevance*0.35)

	return metrics
}

// ======================================================================
// ENHANCEMENT: Configuration Management
// ======================================================================

// AdvancedConfig provides advanced configuration options
type AdvancedConfig struct {
	// Scoring options
	UseAdvancedScoring bool
	ConceptWeight      float64
	PositionWeight     float64
	SentimentWeight    float64
	LengthWeight       float64

	// Output options
	MinSentenceLength int
	MaxSentenceLength int
	EnsureVariety     bool
	RemoveDuplicates  bool

	// Quality options
	CheckQuality    bool
	MinQualityScore float64
	PreferCoherence bool
}

// DefaultAdvancedConfig returns default advanced configuration
func DefaultAdvancedConfig() *AdvancedConfig {
	return &AdvancedConfig{
		UseAdvancedScoring: true,
		ConceptWeight:      0.4,
		PositionWeight:     0.25,
		SentimentWeight:    0.2,
		LengthWeight:       0.15,
		MinSentenceLength:  10,
		MaxSentenceLength:  300,
		EnsureVariety:      true,
		RemoveDuplicates:   true,
		CheckQuality:       true,
		MinQualityScore:    0.6,
		PreferCoherence:    true,
	}
}

// ======================================================================
// ENHANCEMENT: Content Diversity Checker
// ======================================================================

// DiversityChecker ensures content variety
type DiversityChecker struct {
	processedConcepts map[string]bool
	processedPatterns map[string]bool
}

// NewDiversityChecker creates a new checker
func NewDiversityChecker() *DiversityChecker {
	return &DiversityChecker{
		processedConcepts: make(map[string]bool),
		processedPatterns: make(map[string]bool),
	}
}

// CheckDiversity returns true if sentence adds diversity
func (dc *DiversityChecker) CheckDiversity(sentence string, analyzer *TextAnalyzer) bool {
	concepts := analyzer.ExtractConcepts(sentence)

	// Check if this concept has been covered
	for _, c := range concepts {
		if dc.processedConcepts[c.Name] {
			return false // Duplicate concept
		}
	}

	// Check pattern similarity
	pattern := extractKeyWords(sentence)
	if dc.processedPatterns[pattern] {
		return false // Similar pattern
	}

	// Mark as processed
	for _, c := range concepts {
		dc.processedConcepts[c.Name] = true
	}
	dc.processedPatterns[pattern] = true

	return true
}

// Helper function
func extractKeyWords(text string) string {
	words := strings.Fields(strings.ToLower(text))
	if len(words) > 3 {
		return strings.Join(words[:3], "_")
	}
	return strings.Join(words, "_")
}

// ======================================================================
// ENHANCEMENT: Validation Functions
// ======================================================================

// ValidateSummary checks summary quality
func ValidateSummary(summary string) bool {
	if len(strings.TrimSpace(summary)) == 0 {
		return false
	}

	if len(summary) < 10 {
		return false
	}

	// Check for proper punctuation
	if !strings.ContainsAny(summary, ".!?") {
		return false
	}

	return true
}

// ValidateCompression checks compression ratio
func ValidateCompression(ratio float64) bool {
	return ratio >= 0.1 && ratio <= 0.9
}

// ValidateTemplate checks template name
func ValidateTemplate(template string) bool {
	validTemplates := map[string]bool{
		"narrative":     true,
		"bullet-points": true,
		"executive":     true,
		"thematic":      true,
		"chronological": true,
	}
	return validTemplates[template]
}

// ValidateMode checks mode
func ValidateMode(mode string) bool {
	validModes := map[string]bool{
		"extractive":  true,
		"abstractive": true,
		"hybrid":      true,
	}
	return validModes[mode]
}

// ======================================================================
// ENHANCEMENT: Reporting Functions
// ======================================================================

// GenerateQualityReport creates a quality report
func GenerateQualityReport(metrics *QualityMetrics, summaryLength, originalLength int) string {
	var report strings.Builder

	report.WriteString("📊 QUALITY METRICS\n")
	report.WriteString("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	report.WriteString(fmt.Sprintf("Coherence:    %.1f%% %s\n", metrics.Coherence*100, getGrade(metrics.Coherence)))
	report.WriteString(fmt.Sprintf("Completeness: %.1f%% %s\n", metrics.Completeness*100, getGrade(metrics.Completeness)))
	report.WriteString(fmt.Sprintf("Readability:  %.1f%% %s\n", metrics.Readability*100, getGrade(metrics.Readability)))
	report.WriteString(fmt.Sprintf("Relevance:    %.1f%% %s\n", metrics.Relevance*100, getGrade(metrics.Relevance)))
	report.WriteString(fmt.Sprintf("Overall:      %.1f%% %s\n\n", metrics.Overall*100, getGrade(metrics.Overall)))

	compression := 100.0 - (float64(summaryLength)/float64(originalLength))*100.0
	report.WriteString(fmt.Sprintf("Compression Ratio: %.1f%%\n", compression))

	return report.String()
}

// Helper to get grade
func getGrade(score float64) string {
	switch {
	case score >= 0.9:
		return "A+ (Excellent)"
	case score >= 0.8:
		return "A (Very Good)"
	case score >= 0.7:
		return "B (Good)"
	case score >= 0.6:
		return "C (Fair)"
	default:
		return "D (Poor)"
	}
}
