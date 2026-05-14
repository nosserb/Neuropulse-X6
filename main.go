package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ======================================================================
// ATOMIC RESONANCE SYSTEM - Core Components
// ======================================================================

// ComputationalAtom represents an elementary computational unit
type ComputationalAtom struct {
	ID                int
	InternalState     float64
	LocalRules        map[string]float64
	Perceptions       map[int]float64
	Neighbors         []int
	ConnectionWeights map[int]float64
	LastUpdateTime    int64
	EnergyConsumption float64
	Confidence        float64
	Semantic          map[string]float64
	mutex             sync.Mutex
}

// ResonanceNetwork represents the complete atomic network
type ResonanceNetwork struct {
	Atoms              map[int]*ComputationalAtom
	Sigma              float64
	Alpha              float64
	Beta               float64
	IterationCount     int
	TotalEnergy        float64
	Stability          float64
	GlobalField        map[string]float64
	PatternDatabase    map[string][]float64
	mutex              sync.RWMutex
	lastStabilityCheck time.Time
}

// NewResonanceNetwork creates a new atomic resonance network
func NewResonanceNetwork(atomCount int, sigma float64) *ResonanceNetwork {
	network := &ResonanceNetwork{
		Atoms:           make(map[int]*ComputationalAtom),
		Sigma:           sigma,
		Alpha:           0.3,
		Beta:            0.2,
		GlobalField:     make(map[string]float64),
		PatternDatabase: make(map[string][]float64),
	}

	for i := 0; i < atomCount; i++ {
		atom := &ComputationalAtom{
			ID:                i,
			InternalState:     0.5,
			LocalRules:        make(map[string]float64),
			Perceptions:       make(map[int]float64),
			Neighbors:         []int{},
			ConnectionWeights: make(map[int]float64),
			LastUpdateTime:    time.Now().UnixNano(),
			EnergyConsumption: 0.0,
			Confidence:        0.1,
			Semantic:          make(map[string]float64),
		}
		network.Atoms[i] = atom
	}

	return network
}

// ComputeResonance calculates resonance between two atomic states
func (atom *ComputationalAtom) ComputeResonance(neighborState float64, sigma float64) float64 {
	diff := atom.InternalState - neighborState
	distanceSquared := diff * diff
	exponent := -distanceSquared / (2 * sigma * sigma)
	resonance := math.Exp(exponent)

	if resonance > 1.0 {
		resonance = 1.0
	}
	return resonance
}

// UpdateState updates atom's internal state using resonance
func (atom *ComputationalAtom) UpdateState(neighbors map[int]float64, alpha, beta, sigma float64) {
	atom.mutex.Lock()
	defer atom.mutex.Unlock()

	resonanceInfluence := 0.0
	for _, neighborState := range neighbors {
		resonance := atom.ComputeResonance(neighborState, sigma)
		for id, state := range neighbors {
			if _, ok := atom.ConnectionWeights[id]; !ok {
				atom.ConnectionWeights[id] = 0.5
			}
			weight := atom.ConnectionWeights[id]
			resonanceInfluence += weight * resonance * (state - atom.InternalState)
			break
		}
	}

	localInfluence := 0.0
	for _, rule := range atom.LocalRules {
		localInfluence += rule
	}
	for _, perception := range atom.Perceptions {
		localInfluence += perception * 0.5
	}

	dampingFactor := 0.95
	atom.InternalState = atom.InternalState*(1-alpha) + alpha*(atom.InternalState+resonanceInfluence+beta*localInfluence)*dampingFactor

	if atom.InternalState < 0 {
		atom.InternalState = 0
	} else if atom.InternalState > 1 {
		atom.InternalState = 1
	}

	atom.Confidence = math.Min(1.0, atom.Confidence+0.01)
	atom.LastUpdateTime = time.Now().UnixNano()
}

// RelaxationStep performs one relaxation iteration
func (network *ResonanceNetwork) RelaxationStep() {
	network.mutex.Lock()
	defer network.mutex.Unlock()

	previousEnergy := network.TotalEnergy
	network.TotalEnergy = 0.0

	for _, atom := range network.Atoms {
		neighbors := make(map[int]float64)
		for _, neighborID := range atom.Neighbors {
			if neighborAtom, exists := network.Atoms[neighborID]; exists {
				neighbors[neighborID] = neighborAtom.InternalState
			}
		}

		atom.UpdateState(neighbors, network.Alpha, network.Beta, network.Sigma)

		energy := 0.0
		for _, neighborState := range neighbors {
			diff := atom.InternalState - neighborState
			energy += diff * diff
		}
		energy += (1 - atom.Confidence) * 0.5
		network.TotalEnergy += energy
	}

	if previousEnergy > 0 {
		network.Stability = 1.0 - (math.Abs(network.TotalEnergy-previousEnergy) / previousEnergy)
		if network.Stability > 1.0 {
			network.Stability = 1.0
		}
		if network.Stability < -1.0 {
			network.Stability = -1.0
		}
	}

	network.IterationCount++
}

// DetectPatterns identifies emergent patterns
func (network *ResonanceNetwork) DetectPatterns() map[string][]float64 {
	network.mutex.RLock()
	defer network.mutex.RUnlock()

	patterns := make(map[string][]float64)

	avgState := 0.0
	for _, atom := range network.Atoms {
		avgState += atom.InternalState
	}
	avgState /= float64(len(network.Atoms))
	patterns["coherence"] = []float64{avgState}

	patterns["stability"] = []float64{network.Stability}

	avgConfidence := 0.0
	for _, atom := range network.Atoms {
		avgConfidence += atom.Confidence
	}
	avgConfidence /= float64(len(network.Atoms))
	patterns["confidence"] = []float64{avgConfidence}

	return patterns
}

// ======================================================================
// TEXT ANALYZER - Semantic Analysis
// ======================================================================

type ConceptExtraction struct {
	Name       string
	Importance float64
	Frequency  int
}

type SentimentAnalysis struct {
	Score     float64
	Keywords  []string
	Intensity float64
	Polarity  string
}

// TextAnalyzer performs semantic analysis
// AbstractConcept represents abstract semantic concepts
type AbstractConcept struct {
	Word      string
	Type      string // "cause", "action", "theme", "critique"
	Score     float64
	Examples  []string
	Frequency int
}

// SemanticVector represents 11D semantic meaning
type SemanticVector struct {
	Dimensions [11]float64
	Magnitude  float64
}

type TextAnalyzer struct {
	Network          *ResonanceNetwork
	Vocabulary       map[string]int
	AbstractConcepts []AbstractConcept
	SemanticVectors  map[string]*SemanticVector
}

// NewTextAnalyzer creates analyzer
func NewTextAnalyzer(network *ResonanceNetwork) *TextAnalyzer {
	return &TextAnalyzer{
		Network:          network,
		Vocabulary:       make(map[string]int),
		AbstractConcepts: make([]AbstractConcept, 0),
		SemanticVectors:  make(map[string]*SemanticVector),
	}
}

// AnalyzeSentiments performs sentiment analysis
func (ta *TextAnalyzer) AnalyzeSentiments(text string) SentimentAnalysis {
	positiveWords := map[string]float64{
		"excellent": 0.95, "amazing": 0.92, "wonderful": 0.90, "great": 0.85,
		"good": 0.75, "nice": 0.70, "beautiful": 0.88, "brilliant": 0.93,
		"innovative": 0.88, "powerful": 0.82, "effective": 0.80, "important": 0.85,
	}

	negativeWords := map[string]float64{
		"terrible": 0.95, "awful": 0.92, "bad": 0.80, "worse": 0.85,
		"poor": 0.75, "wrong": 0.70, "failure": 0.88, "weak": 0.75,
		"ineffective": 0.80, "problematic": 0.75, "difficult": 0.60,
	}

	words := strings.Fields(strings.ToLower(text))
	score := 0.5
	foundKeywords := []string{}
	intensity := 0.0

	for _, word := range words {
		word = strings.Trim(word, ",.!?;:")
		if val, ok := positiveWords[word]; ok {
			score += (val - 0.5) * 0.1
			foundKeywords = append(foundKeywords, word)
			intensity += val
		} else if val, ok := negativeWords[word]; ok {
			score -= (val - 0.5) * 0.1
			foundKeywords = append(foundKeywords, word)
			intensity += val
		}
	}

	if score < 0 {
		score = 0
	} else if score > 1 {
		score = 1
	}

	polarity := "neutral"
	if score > 0.6 {
		polarity = "positive"
	} else if score < 0.4 {
		polarity = "negative"
	}

	if len(foundKeywords) > 0 {
		intensity /= float64(len(foundKeywords))
	}

	return SentimentAnalysis{
		Score:     score,
		Keywords:  foundKeywords,
		Intensity: intensity,
		Polarity:  polarity,
	}
}

// ExtractConcepts extracts key concepts
func (ta *TextAnalyzer) ExtractConcepts(text string) []ConceptExtraction {
	words := strings.Fields(strings.ToLower(text))
	wordFreq := make(map[string]int)

	stopwords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true, "but": true,
		"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
		"is": true, "are": true, "was": true, "were": true, "be": true,
		"have": true, "has": true, "had": true, "do": true, "does": true, "did": true,
		"will": true, "would": true, "could": true, "should": true, "may": true,
	}

	for _, word := range words {
		word = strings.Trim(word, ",.!?;:")
		if len(word) > 3 && !stopwords[word] {
			wordFreq[word]++
		}
	}

	concepts := []ConceptExtraction{}
	for word, freq := range wordFreq {
		importance := math.Log(float64(freq)+1) / math.Log(float64(len(words)))
		concepts = append(concepts, ConceptExtraction{
			Name:       word,
			Importance: importance,
			Frequency:  freq,
		})
	}

	sort.Slice(concepts, func(i, j int) bool {
		return concepts[i].Importance > concepts[j].Importance
	})

	if len(concepts) > 20 {
		concepts = concepts[:20]
	}

	return concepts
}

// AnalyzeAbstractConcepts detects abstract themes and concepts
func (ta *TextAnalyzer) AnalyzeAbstractConcepts(text string, sentences []string) []AbstractConcept {
	abstractMap := map[string][]string{
		"misery":       {"pauvreté", "indigence", "besoin", "manque", "misère", "poverty", "need"},
		"exploitation": {"trafiquer", "profiter", "abuser", "exploitation", "exploiter"},
		"sacrifice":    {"renoncer", "abandon", "dévouement", "sacrifice", "surrender"},
		"violence":     {"maltraitance", "cruauté", "brutalité", "violence", "abuse"},
		"oppression":   {"esclavage", "domination", "tyrannie", "oppression", "enslave"},
		"injustice":    {"inégalité", "discrimination", "abus", "injustice", "unfair"},
		"resistance":   {"rébellion", "opposition", "lutte", "resistance", "combat"},
		"triumph":      {"victoire", "succès", "triomphe", "victoire", "success"},
		"love":         {"amour", "affection", "tendresse", "amour", "care"},
		"loss":         {"perte", "décès", "mort", "loss", "death"},
	}

	textLower := strings.ToLower(text)
	_ = textLower // For future semantic analysis
	results := []AbstractConcept{}

	for concept, keywords := range abstractMap {
		frequency := 0
		var examples []string

		for _, sentence := range sentences {
			senLower := strings.ToLower(sentence)
			for _, kw := range keywords {
				if strings.Contains(senLower, kw) {
					frequency++
					examples = append(examples, sentence)
				}
			}
		}

		if frequency > 0 {
			score := float64(frequency) / float64(len(sentences))
			results = append(results, AbstractConcept{
				Word:      concept,
				Type:      "theme",
				Score:     score,
				Examples:  examples,
				Frequency: frequency,
			})
		}
	}

	ta.AbstractConcepts = results
	return results
}

// BuildSemanticVector creates 11D semantic representation of a word
func (ta *TextAnalyzer) BuildSemanticVector(word string) *SemanticVector {
	sv := &SemanticVector{}

	// Dimension 0: Frequency in text
	if freq, ok := ta.Vocabulary[word]; ok {
		sv.Dimensions[0] = math.Min(1.0, float64(freq)/10.0)
	}

	// Dimension 1: Sentiment (negative -1 to positive +1)
	sentimentMap := map[string]float64{
		"good": 0.8, "bad": -0.8, "beautiful": 0.9, "terrible": -0.9,
		"love": 0.9, "hate": -0.9, "excellent": 0.9, "poor": -0.8,
	}
	if sent, ok := sentimentMap[word]; ok {
		sv.Dimensions[1] = (sent + 1) / 2
	} else {
		sv.Dimensions[1] = 0.5
	}

	// Dimension 2: Concreteness (abstract 0 to concrete 1)
	abstractWords := map[string]bool{
		"thought": true, "idea": true, "concept": true, "theory": true,
		"love": true, "justice": true, "freedom": true,
	}
	if abstractWords[word] {
		sv.Dimensions[2] = 0.3
	} else {
		sv.Dimensions[2] = 0.7
	}

	// Dimension 3-10: Semantic features (simplified)
	for i := 3; i < 11; i++ {
		sv.Dimensions[i] = 0.5 + (math.Sin(float64(i)*float64(len(word)))/2.0)*0.3
	}

	// Calculate magnitude
	var mag float64
	for _, d := range sv.Dimensions {
		mag += d * d
	}
	sv.Magnitude = math.Sqrt(mag)

	return sv
}

// ExtractMathExpressions detects math expressions
func (ta *TextAnalyzer) ExtractMathExpressions(text string) []string {
	patterns := []string{
		`\$[^\$]+\$`,
		`\$\$[^\$]+\$\$`,
		`\\\([^\)]+\\\)`,
		`\\\[[^\]]+\\\]`,
		`[a-zA-Z]+\([^)]*\)`,
		`\b\d+[\+\-\*/÷]\d+\b`,
		`\b\d+\.\d+\b`,
	}

	expressions := []string{}
	seen := make(map[string]bool)

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindAllString(text, -1)
		for _, match := range matches {
			if !seen[match] {
				expressions = append(expressions, match)
				seen[match] = true
			}
		}
	}

	return expressions
}

// ======================================================================
// SUMMARY ENGINE - Main Summarization
// ======================================================================

type SummarySentence struct {
	Index     int
	Content   string
	Score     float64
	Concepts  []string
	Sentiment float64
}

type SummaryEngine struct {
	Network          *ResonanceNetwork
	Analyzer         *TextAnalyzer
	CompressionRatio float64
	Mode             string
}

// NewSummaryEngine creates engine
func NewSummaryEngine(compressionRatio float64, mode string) *SummaryEngine {
	network := NewResonanceNetwork(256, 0.5)
	analyzer := NewTextAnalyzer(network)

	return &SummaryEngine{
		Network:          network,
		Analyzer:         analyzer,
		CompressionRatio: compressionRatio,
		Mode:             mode,
	}
}

// ScoreSentences scores each sentence
func (se *SummaryEngine) ScoreSentences(text string) []SummarySentence {
	sentences := strings.Split(text, ". ")

	scoredSentences := []SummarySentence{}

	allConcepts := se.Analyzer.ExtractConcepts(text)
	conceptMap := make(map[string]float64)
	for _, c := range allConcepts {
		conceptMap[c.Name] = c.Importance
	}

	for i, sentence := range sentences {
		if len(strings.TrimSpace(sentence)) < 5 {
			continue
		}

		concepts := se.Analyzer.ExtractConcepts(sentence)
		conceptScore := 0.0
		conceptNames := []string{}

		for _, c := range concepts {
			conceptScore += conceptMap[c.Name]
			conceptNames = append(conceptNames, c.Name)
		}

		if len(concepts) > 0 {
			conceptScore /= float64(len(concepts))
		}

		positionScore := 1.0 / (1.0 + float64(i)/10.0)

		sentiment := se.Analyzer.AnalyzeSentiments(sentence)
		sentimentScore := math.Abs(sentiment.Score-0.5) * 0.5

		words := strings.Fields(sentence)
		lengthScore := 1.0 - math.Abs(float64(len(words)-15)/30.0)
		if lengthScore < 0 {
			lengthScore = 0
		}

		totalScore := 0.4*conceptScore + 0.25*positionScore + 0.2*sentimentScore + 0.15*lengthScore

		scoredSentences = append(scoredSentences, SummarySentence{
			Index:     i,
			Content:   sentence,
			Score:     totalScore,
			Concepts:  conceptNames,
			Sentiment: sentiment.Score,
		})
	}

	return scoredSentences
}

// ExtractiveSum creates summary by selecting sentences
func (se *SummaryEngine) ExtractiveSum(text string) string {
	scoredSentences := se.ScoreSentences(text)

	sort.Slice(scoredSentences, func(i, j int) bool {
		return scoredSentences[i].Score > scoredSentences[j].Score
	})

	targetCount := int(math.Ceil(float64(len(scoredSentences)) * (1 - se.CompressionRatio)))
	if targetCount < 1 {
		targetCount = 1
	}

	selectedSentences := scoredSentences[:targetCount]

	sort.Slice(selectedSentences, func(i, j int) bool {
		return selectedSentences[i].Index < selectedSentences[j].Index
	})

	summary := ""
	for _, s := range selectedSentences {
		summary += strings.TrimSpace(s.Content) + ". "
	}

	return strings.TrimSpace(summary)
}

// AdvancedParaphrase transforms sentence using 6 paraphrase categories
func (se *SummaryEngine) AdvancedParaphrase(sentence string, category string) string {
	sentence = strings.TrimSpace(sentence)
	if strings.HasSuffix(sentence, ".") {
		sentence = sentence[:len(sentence)-1]
	}

	switch category {
	case "BE_VERBS":
		// Replace "is/are" with more sophisticated verbs
		sentence = strings.ReplaceAll(sentence, " is ", " constitutes ")
		sentence = strings.ReplaceAll(sentence, " are ", " represent ")
		sentence = strings.ReplaceAll(sentence, " was ", " proved to be ")

	case "ACTION":
		// Strengthen action words
		sentence = strings.ReplaceAll(sentence, " uses ", " leverages ")
		sentence = strings.ReplaceAll(sentence, " makes ", " facilitates ")
		sentence = strings.ReplaceAll(sentence, " shows ", " demonstrates ")
		sentence = strings.ReplaceAll(sentence, " helps ", " enables ")

	case "INTENSITY":
		// Increase intensity
		sentence = strings.ReplaceAll(sentence, "good", "excellent")
		sentence = strings.ReplaceAll(sentence, "bad", "severe")
		sentence = strings.ReplaceAll(sentence, "important", "critical")
		sentence = strings.ReplaceAll(sentence, "interesting", "remarkable")

	case "CAUSAL":
		// Add causal relationships
		sentence = strings.ReplaceAll(sentence, " because ", " due to the fact that ")
		sentence = strings.ReplaceAll(sentence, " so ", " consequently ")
		sentence = strings.ReplaceAll(sentence, " thus ", " therefore ")

	case "ADDITION":
		// Add connectors
		sentence = strings.ReplaceAll(sentence, " also ", " furthermore ")
		sentence = strings.ReplaceAll(sentence, " too ", " in addition ")

	case "CONTRAST":
		// Better contrast words
		sentence = strings.ReplaceAll(sentence, " but ", " however ")
		sentence = strings.ReplaceAll(sentence, " yet ", " nevertheless ")
	}

	return sentence
}

// HumanizeSentence makes sentence more natural with multiple techniques
func (se *SummaryEngine) HumanizeSentence(sentence string) string {
	sentence = strings.TrimSpace(sentence)
	if strings.HasSuffix(sentence, ".") {
		sentence = sentence[:len(sentence)-1]
	}

	// Apply multiple paraphrase categories
	categories := []string{"BE_VERBS", "ACTION", "INTENSITY", "CAUSAL"}
	result := sentence

	for _, cat := range categories {
		if rand.Intn(2) == 0 {
			result = se.AdvancedParaphrase(result, cat)
		}
	}

	// Add sentiment-aware opener
	sentiment := se.Analyzer.AnalyzeSentiments(result)

	openers := map[string][]string{
		"positive": {"Notably", "Remarkably", "Significantly", "Importantly"},
		"negative": {"Critically", "Concerningly", "Alarmingly", "Troublingly"},
		"neutral":  {"In this context", "Fundamentally", "Generally", "Essentially"},
	}

	polarity := "neutral"
	if sentiment.Score > 0.6 {
		polarity = "positive"
	} else if sentiment.Score < 0.4 {
		polarity = "negative"
	}

	if len(openers[polarity]) > 0 {
		idx := rand.Intn(len(openers[polarity]))
		result = openers[polarity][idx] + ", " + result
	}

	return result
}

// CombineWithConnectors combines sentences with transitions
func (se *SummaryEngine) CombineWithConnectors(sentences []string) string {
	if len(sentences) == 0 {
		return ""
	}

	if len(sentences) == 1 {
		return sentences[0] + "."
	}

	connectors := []string{
		"Furthermore, ",
		"Additionally, ",
		"Moreover, ",
		"In addition, ",
		"Notably, ",
		"Interestingly, ",
		"Consequently, ",
		"As a result, ",
		"In light of this, ",
		"It should be noted that ",
	}

	result := sentences[0]
	if !strings.HasSuffix(result, ".") {
		result += "."
	}

	for i := 1; i < len(sentences); i++ {
		connector := connectors[(i-1)%len(connectors)]
		s := sentences[i]
		if !strings.HasSuffix(s, ".") {
			s += "."
		}
		result += " " + connector + s
	}

	return result
}

// AbstractiveSum creates summary with humanization
func (se *SummaryEngine) AbstractiveSum(text string) string {
	scoredSentences := se.ScoreSentences(text)

	sort.Slice(scoredSentences, func(i, j int) bool {
		return scoredSentences[i].Score > scoredSentences[j].Score
	})

	targetCount := int(math.Ceil(float64(len(scoredSentences)) * (1 - se.CompressionRatio)))
	if targetCount < 1 {
		targetCount = 1
	}

	selectedSentences := scoredSentences[:targetCount]

	humanizedSentences := []string{}
	for _, s := range selectedSentences {
		humanized := se.HumanizeSentence(s.Content)
		humanizedSentences = append(humanizedSentences, humanized)
	}

	return se.CombineWithConnectors(humanizedSentences)
}

// GenerateIntelligentSummary creates summary using atomic resonance and abstract concepts
func (se *SummaryEngine) GenerateIntelligentSummary(text string) string {
	sentences := strings.Split(text, ". ")
	if len(sentences) == 0 {
		return text
	}

	// Extract abstract concepts
	abstractConcepts := se.Analyzer.AnalyzeAbstractConcepts(text, sentences)

	// Build semantic vectors for better concept matching
	for _, concept := range se.Analyzer.ExtractConcepts(text) {
		se.Analyzer.SemanticVectors[concept.Name] = se.Analyzer.BuildSemanticVector(concept.Name)
	}

	// Score sentences with abstract concept awareness
	scored := se.ScoreSentences(text)

	// Boost sentences that contain abstract concepts
	for i := range scored {
		for _, ac := range abstractConcepts {
			if strings.Contains(strings.ToLower(scored[i].Content), strings.ToLower(ac.Word)) {
				scored[i].Score *= (1.0 + ac.Score) // Boost relevant sentences
			}
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	targetCount := int(math.Ceil(float64(len(scored)) * (1 - se.CompressionRatio)))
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

// Summarize is main entry point with improved intelligence
func (se *SummaryEngine) Summarize(text string) map[string]interface{} {
	result := make(map[string]interface{})

	text = strings.TrimSpace(text)

	mathExpressions := se.Analyzer.ExtractMathExpressions(text)
	concepts := se.Analyzer.ExtractConcepts(text)
	sentiment := se.Analyzer.AnalyzeSentiments(text)

	// Use intelligent summarization based on compression ratio
	var summary string
	if se.CompressionRatio > 0.7 {
		summary = se.GenerateIntelligentSummary(text)
	} else if se.CompressionRatio > 0.4 {
		summary = se.AbstractiveSum(text)
	} else {
		summary = se.ExtractiveSum(text)
	}

	if len(mathExpressions) > 0 {
		for _, mathExpr := range mathExpressions {
			if !strings.Contains(summary, mathExpr) {
				summary += fmt.Sprintf(" [Mathematical: %s]", mathExpr)
			}
		}
	}

	result["summary"] = summary
	result["compression_ratio"] = se.CompressionRatio
	result["concepts_count"] = len(concepts)
	result["sentiment"] = sentiment.Polarity
	result["original_length"] = len(text)
	result["summary_length"] = len(summary)

	return result
}

// SummarizeWithTemplate summarizes text and applies template formatting
func (se *SummaryEngine) SummarizeWithTemplate(text string, templateType string) map[string]interface{} {
	result := make(map[string]interface{})

	text = strings.TrimSpace(text)

	// Extract analysis info
	concepts := se.Analyzer.ExtractConcepts(text)
	sentiment := se.Analyzer.AnalyzeSentiments(text)

	// Score sentences for template formatting
	scoredSentences := se.ScoreSentences(text)

	// Create formatter with config
	config := NewSummaryConfig(se.Mode, se.CompressionRatio, templateType)
	formatter := NewTemplateFormatter(config)

	// Apply template and get formatted summary
	summary := formatter.ApplyTemplate(se.Analyzer, text, scoredSentences)

	result["summary"] = summary
	result["compression_ratio"] = se.CompressionRatio
	result["concepts_count"] = len(concepts)
	result["sentiment"] = sentiment.Polarity
	result["original_length"] = len(text)
	result["summary_length"] = len(summary)
	result["template_type"] = templateType

	return result
}

// ======================================================================
// MAIN PROGRAM
// ======================================================================

func main() {
	// Command line flags
	mode := flag.String("mode", "abstractive", "summarization mode: extractive, abstractive, hybrid")
	compression := flag.Float64("compression", 0.5, "compression ratio (0.1-0.9)")
	inputFile := flag.String("input", "", "input text file")
	outputJSON := flag.Bool("json", false, "output as JSON")
	showStats := flag.Bool("stats", true, "show statistics")
	template := flag.String("template", "narrative", "output template: narrative, bullet-points, executive, thematic, chronological")

	flag.Parse()

	// Input validation
	if *compression < 0.1 || *compression > 0.9 {
		fmt.Println("❌ Compression ratio must be between 0.1 and 0.9")
		os.Exit(1)
	}

	// Read input
	var text string
	if *inputFile != "" {
		data, err := os.ReadFile(*inputFile)
		if err != nil {
			fmt.Printf("❌ Error reading file: %v\n", err)
			os.Exit(1)
		}
		text = string(data)
	} else {
		// Read from stdin
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			text += scanner.Text() + "\n"
		}
		if scanner.Err() != nil {
			fmt.Printf("❌ Error reading stdin: %v\n", scanner.Err())
			os.Exit(1)
		}
	}

	if text == "" {
		fmt.Println("❌ No input text provided")
		os.Exit(1)
	}

	// Create engine
	fmt.Printf("🧠 Neuropulse X6-V1.0.0 - Advanced Text Summarization Engine\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")
	fmt.Printf("⚙️  Configuration:\n")
	fmt.Printf("   Mode: %s\n", *mode)
	fmt.Printf("   Compression: %.1f%%\n", (*compression)*100)
	fmt.Printf("   Template: %s\n", *template)
	fmt.Printf("   Input length: %d characters\n\n", len(text))

	start := time.Now()
	engine := NewSummaryEngine(*compression, *mode)

	fmt.Printf("⏳ Processing...\n")
	result := engine.SummarizeWithTemplate(text, *template)
	elapsed := time.Since(start)

	fmt.Printf("✅ Complete in %.2f seconds\n\n", elapsed.Seconds())

	// Output
	if *outputJSON {
		jsonOutput, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(jsonOutput))
	} else {
		fmt.Printf("📋 SUMMARY\n")
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("%s\n\n", result["summary"])

		if *showStats {
			fmt.Printf("📊 STATISTICS\n")
			fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
			fmt.Printf("Original length: %d chars\n", result["original_length"])
			fmt.Printf("Summary length: %d chars\n", result["summary_length"])
			fmt.Printf("Compression ratio: %.1f%%\n", (*compression)*100)
			fmt.Printf("Key concepts: %d\n", result["concepts_count"])
			fmt.Printf("Sentiment: %v\n", result["sentiment"])
			fmt.Printf("Processing time: %.2f seconds\n", elapsed.Seconds())
		}
	}
}
