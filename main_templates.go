package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// ======================================================================
// TEMPLATE SYSTEM - Structured Output Generation
// ======================================================================

// SummaryConfig defines the summarization constraints and structure
type SummaryConfig struct {
	Mode              string // extractive, abstractive, hybrid
	Compression       float64
	Template          string // bullet-points, executive, chronological, thematic, narrative
	Structure         string // Intro | Body | Conclusion
	ForceBullets      bool
	MaxBullets        int
	IntroLength       float64 // % of total
	BodyLength        float64 // % of total
	ConclusionLength  float64 // % of total
	SeparateParagraph bool
}

// TemplateFormatter handles output structuring
type TemplateFormatter struct {
	config    *SummaryConfig
	sentences []string
	concepts  map[string]float64
	themes    []Theme
}

// Theme represents a document theme
type Theme struct {
	Name       string
	Concepts   []string
	Importance float64
	Sentences  []int // indices
}

// NewSummaryConfig creates default configuration
func NewSummaryConfig(mode string, compression float64, template string) *SummaryConfig {
	return &SummaryConfig{
		Mode:              mode,
		Compression:       compression,
		Template:          template,
		Structure:         "Intro | Body | Conclusion",
		ForceBullets:      (template == "bullet-points" || template == "executive"),
		MaxBullets:        5,
		IntroLength:       0.2,
		BodyLength:        0.7,
		ConclusionLength:  0.1,
		SeparateParagraph: true,
	}
}

// NewTemplateFormatter creates a formatter instance
func NewTemplateFormatter(config *SummaryConfig) *TemplateFormatter {
	return &TemplateFormatter{
		config:    config,
		sentences: []string{},
		concepts:  make(map[string]float64),
		themes:    []Theme{},
	}
}

// ParseSentences splits text into sentences
func (tf *TemplateFormatter) ParseSentences(text string) []string {
	// Split by common sentence delimiters
	sentenceRegex := regexp.MustCompile(`[.!?]+`)
	parts := sentenceRegex.Split(text, -1)

	var sentences []string
	for _, part := range parts {
		s := strings.TrimSpace(part)
		if len(s) > 10 {
			sentences = append(sentences, s)
		}
	}
	tf.sentences = sentences
	return sentences
}

// ExtractThemes identifies main themes in text
func (tf *TemplateFormatter) ExtractThemes(analyzer *TextAnalyzer, text string) []Theme {
	concepts := analyzer.ExtractConcepts(text)

	// Sort concepts by importance
	sort.Slice(concepts, func(i, j int) bool {
		return concepts[i].Importance > concepts[j].Importance
	})

	// Create themes from top concepts
	var themes []Theme
	maxThemes := 4
	topConcepts := concepts
	if len(concepts) > maxThemes {
		topConcepts = concepts[:maxThemes]
	}

	for _, concept := range topConcepts {
		theme := Theme{
			Name:       concept.Name,
			Concepts:   []string{concept.Name},
			Importance: concept.Importance,
			Sentences:  []int{},
		}

		// Map sentences to theme
		for sidx, sent := range tf.sentences {
			if strings.Contains(strings.ToLower(sent), strings.ToLower(concept.Name)) {
				theme.Sentences = append(theme.Sentences, sidx)
			}
		}

		if len(theme.Sentences) > 0 {
			themes = append(themes, theme)
		}

		if len(themes) >= maxThemes {
			break
		}
	}

	// Add abstract concepts info
	for i := range themes {
		if len(analyzer.AbstractConcepts) > 0 {
			for _, ac := range analyzer.AbstractConcepts {
				themes[i].Concepts = append(themes[i].Concepts, ac.Word)
			}
		}
	}

	tf.themes = themes
	return themes
}

// FormatBulletPoints creates bullet-point summary
func (tf *TemplateFormatter) FormatBulletPoints(sentences []string, scoredSentences []SummarySentence) string {
	// Select top scored sentences as bullet points
	selectedCount := tf.config.MaxBullets
	if len(scoredSentences) < selectedCount {
		selectedCount = len(scoredSentences)
	}

	var bullets []string
	for i := 0; i < selectedCount; i++ {
		if i < len(scoredSentences) {
			text := scoredSentences[i].Content
			// Shorten if needed
			if len(text) > 100 {
				text = text[:100] + "..."
			}
			bullets = append(bullets, fmt.Sprintf("• %s", text))
		}
	}

	return strings.Join(bullets, "\n")
}

// FormatExecutive creates executive summary (intro + bullets)
func (tf *TemplateFormatter) FormatExecutive(analyzer *TextAnalyzer, text string, scoredSentences []SummarySentence) string {
	// Generate opening synthesis
	opening := tf.GenerateIntelligentOpening(analyzer, text, scoredSentences)

	// Add top bullets
	var bullets []string
	maxBullets := 3
	for i := 0; i < maxBullets && i < len(scoredSentences); i++ {
		text := scoredSentences[i].Content
		if len(text) > 80 {
			text = text[:80] + "..."
		}
		bullets = append(bullets, fmt.Sprintf("• %s", text))
	}

	result := opening + "\n\n"
	if len(bullets) > 0 {
		result += strings.Join(bullets, "\n") + "\n\n"
	}

	// Add conclusion
	conclusion := tf.GenerateIntelligentConclusion(analyzer, text, scoredSentences)
	result += conclusion

	return result
}

// FormatThematic creates thematic organization
func (tf *TemplateFormatter) FormatThematic(analyzer *TextAnalyzer, text string, scoredSentences []SummarySentence) string {
	themes := tf.ExtractThemes(analyzer, text)

	var result strings.Builder
	result.WriteString("🎯 THEMATIC SUMMARY\n")
	result.WriteString(strings.Repeat("─", 50) + "\n\n")

	for _, theme := range themes {
		result.WriteString(fmt.Sprintf("📍 %s\n", strings.ToUpper(theme.Name)))

		// Find best sentences for this theme
		var themedSentences []string
		for _, sidx := range theme.Sentences {
			if sidx < len(tf.sentences) {
				themedSentences = append(themedSentences, tf.sentences[sidx])
			}
		}

		// Also search in scored sentences
		for _, scored := range scoredSentences {
			if strings.Contains(strings.ToLower(scored.Content), strings.ToLower(theme.Name)) {
				if !contains(themedSentences, scored.Content) {
					themedSentences = append(themedSentences, scored.Content)
				}
			}
		}

		// Limit sentences per theme
		if len(themedSentences) > 2 {
			themedSentences = themedSentences[:2]
		}

		for _, sent := range themedSentences {
			result.WriteString(fmt.Sprintf("  • %s\n", sent))
		}
		result.WriteString("\n")
	}

	return result.String()
}

// FormatChronological creates chronological narrative
func (tf *TemplateFormatter) FormatChronological(analyzer *TextAnalyzer, text string, scoredSentences []SummarySentence) string {
	// Preserve sentence order but filter by score
	var result strings.Builder
	result.WriteString("📅 NARRATIVE SUMMARY\n")
	result.WriteString(strings.Repeat("─", 50) + "\n\n")

	// Create threshold for filtering
	threshold := 0.3
	sentenceCount := 0
	maxSentences := 5

	for _, scored := range scoredSentences {
		if scored.Score > threshold && sentenceCount < maxSentences {
			result.WriteString(scored.Content + " ")
			sentenceCount++
		}
	}

	// Add intelligent conclusion
	conclusion := tf.GenerateIntelligentConclusion(analyzer, text, scoredSentences)
	result.WriteString("\n\n" + conclusion)

	return result.String()
}

// FormatNarrative creates a flowing narrative summary
func (tf *TemplateFormatter) FormatNarrative(analyzer *TextAnalyzer, text string, scoredSentences []SummarySentence) string {
	var result strings.Builder

	// Intro
	intro := tf.GenerateIntelligentOpening(analyzer, text, scoredSentences)
	result.WriteString(intro + "\n\n")

	// Body - synthesized content
	body := tf.SynthesizeBody(analyzer, text, scoredSentences)
	result.WriteString(body + "\n\n")

	// Conclusion
	conclusion := tf.GenerateIntelligentConclusion(analyzer, text, scoredSentences)
	result.WriteString(conclusion)

	return result.String()
}

// GenerateIntelligentOpening creates context-aware opening
func (tf *TemplateFormatter) GenerateIntelligentOpening(analyzer *TextAnalyzer, text string, scoredSentences []SummarySentence) string {
	sentiment := analyzer.AnalyzeSentiments(text)
	topConcepts := analyzer.ExtractConcepts(text)

	// Get top concept
	topConcept := ""
	topScore := 0.0
	for _, concept := range topConcepts {
		if concept.Importance > topScore {
			topScore = concept.Importance
			topConcept = concept.Name
		}
	}

	// Select opening template based on sentiment
	openings := []string{
		fmt.Sprintf("The central theme of %s involves", topConcept),
		fmt.Sprintf("Fundamentally, %s plays a critical role in", topConcept),
		fmt.Sprintf("At its core, the discussion around %s reveals", topConcept),
		fmt.Sprintf("The essence of %s demonstrates", topConcept),
		fmt.Sprintf("Within the context of %s, one discovers", topConcept),
	}

	if sentiment.Polarity == "negative" {
		openings = append(openings,
			fmt.Sprintf("Notably, the challenges surrounding %s include", topConcept),
			fmt.Sprintf("The complexities of %s highlight", topConcept),
		)
	} else if sentiment.Polarity == "positive" {
		openings = append(openings,
			fmt.Sprintf("The benefits of %s demonstrate", topConcept),
			fmt.Sprintf("Significantly, %s shows promise in", topConcept),
		)
	}

	// Select random opening
	opening := openings[0]
	if len(openings) > 1 {
		opening = openings[len(openings)/2]
	}

	return opening
}

// GenerateIntelligentConclusion creates context-aware conclusion
func (tf *TemplateFormatter) GenerateIntelligentConclusion(analyzer *TextAnalyzer, text string, scoredSentences []SummarySentence) string {
	sentiment := analyzer.AnalyzeSentiments(text)

	conclusions := []string{
		"In summary, these elements combine to form a coherent understanding.",
		"Ultimately, this reveals the interconnected nature of the subject matter.",
		"Therefore, the implications are substantial and far-reaching.",
		"Consequently, one must consider the broader context and ramifications.",
		"In essence, the evidence points toward a clear resolution.",
	}

	if sentiment.Polarity == "negative" {
		conclusions = append(conclusions,
			"Nevertheless, addressing these challenges remains critical.",
			"Despite the obstacles, solutions are within reach.",
		)
	} else if sentiment.Polarity == "positive" {
		conclusions = append(conclusions,
			"This advancement opens new possibilities for the future.",
			"These developments mark a significant step forward.",
		)
	}

	// Select conclusion
	idx := len(scoredSentences) % len(conclusions)
	return conclusions[idx]
}

// SynthesizeBody creates synthesized middle content
func (tf *TemplateFormatter) SynthesizeBody(analyzer *TextAnalyzer, text string, scoredSentences []SummarySentence) string {
	// Create synthesized content bridges
	connectors := []string{
		"Furthermore,",
		"Additionally,",
		"Moreover,",
		"Importantly,",
		"Significantly,",
		"Notably,",
		"Indeed,",
		"Essentially,",
	}

	var body strings.Builder

	// Take top 2-3 scored sentences and synthesize between them
	maxSentences := 3
	if len(scoredSentences) > maxSentences {
		scoredSentences = scoredSentences[:maxSentences]
	}

	for i, scored := range scoredSentences {
		if i > 0 && i < len(connectors) {
			body.WriteString(connectors[i] + " ")
		}
		body.WriteString(scored.Content + " ")
	}

	return body.String()
}

// ApplyTemplate formats summary according to selected template
func (tf *TemplateFormatter) ApplyTemplate(analyzer *TextAnalyzer, text string, scoredSentences []SummarySentence) string {
	tf.ParseSentences(text)

	switch tf.config.Template {
	case "bullet-points":
		return tf.FormatBulletPoints(tf.sentences, scoredSentences)

	case "executive":
		return tf.FormatExecutive(analyzer, text, scoredSentences)

	case "thematic":
		return tf.FormatThematic(analyzer, text, scoredSentences)

	case "chronological":
		return tf.FormatChronological(analyzer, text, scoredSentences)

	case "narrative":
		return tf.FormatNarrative(analyzer, text, scoredSentences)

	default:
		// Default: return best sentences with connectors
		var result strings.Builder
		for i, scored := range scoredSentences {
			if i > 0 && i < len(scoredSentences) {
				connectors := []string{"Furthermore,", "Additionally,", "Moreover,"}
				result.WriteString(" " + connectors[i%len(connectors)] + " ")
			}
			result.WriteString(scored.Content)
		}
		return result.String()
	}
}

// Helper function
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
