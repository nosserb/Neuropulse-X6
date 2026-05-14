# 🧠 CONTRIBUTING TO NEUROPULSE X6

## Getting Started

### Clone the Repository
```bash
cd /path/to/Neuropulse-X6-V1.0.0
```

### Build
```bash
go build -o neuropulse-x6 main.go
```

### Test Your Changes
```bash
# Create a test file
echo "Test content..." > test.txt

# Run the program
./neuropulse-x6 -input test.txt -compression 0.5
```

---

## Code Organization

The project is currently a single `main.go` file organized into sections:

### 1. Atomic Resonance System (~150 lines)
- `ComputationalAtom` struct
- `ResonanceNetwork` struct
- Resonance computation
- State updates and relaxation

### 2. Text Analyzer (~200 lines)
- `TextAnalyzer` struct
- Sentiment analysis
- Concept extraction
- Math expression detection

### 3. Summary Engine (~300 lines)
- `SummaryEngine` struct
- Sentence scoring
- Extractive/Abstractive modes
- Humanization

### 4. Main Program (~100 lines)
- CLI argument parsing
- File I/O
- Output formatting

---

## Areas for Contribution

### High Priority
1. **Multi-language Support**
   - Adapt stemming/stopwords for French, Spanish, German, etc.
   - Location: Modify `ExtractConcepts()` stopwords map

2. **Better Concept Extraction**
   - Implement TF-IDF properly
   - Add N-gram extraction
   - Location: `TextAnalyzer.ExtractConcepts()`

3. **Advanced Paraphrasing**
   - Expand paraphrase dictionary
   - Context-aware transformations
   - Location: `SummaryEngine.HumanizeSentence()`

### Medium Priority
1. **Book/Chapter Support**
   - Detect chapter breaks
   - Generate per-chapter summaries
   - Create overall summary

2. **Named Entity Recognition**
   - Identify people, places, organizations
   - Preserve in summary

3. **Fact-checking Mode**
   - Verify important claims
   - Highlight uncertainties

### Low Priority
1. **GUI Interface**
2. **REST API**
3. **Real-time Streaming**

---

## Testing Checklist

Before submitting a change:

```bash
# 1. Ensure it compiles
go build -o neuropulse-x6 main.go

# 2. Test basic functionality
echo "Artificial intelligence is transforming the world. Machine learning enables computers to learn from data. Deep learning powers modern AI systems. The future of AI is bright." | ./neuropulse-x6 -compression 0.5

# 3. Test different compression levels
./neuropulse-x6 -input sample_text.txt -compression 0.2
./neuropulse-x6 -input sample_text.txt -compression 0.5
./neuropulse-x6 -input sample_text.txt -compression 0.8

# 4. Test different modes
./neuropulse-x6 -input sample_text.txt -mode extractive
./neuropulse-x6 -input sample_text.txt -mode abstractive

# 5. Test JSON output
./neuropulse-x6 -input sample_text.txt -json | jq .
```

---

## Code Style

Follow Go conventions:
- Use `camelCase` for variables and functions
- Use `PascalCase` for exported types
- Maximum line length: 120 characters
- Use comments for public functions
- Use `const` for configuration values

Example:
```go
// ExtractConcepts extracts key concepts from text using TF-IDF
func (ta *TextAnalyzer) ExtractConcepts(text string) []ConceptExtraction {
    // Implementation...
}
```

---

## Git Workflow

1. **Create a feature branch**
   ```bash
   git checkout -b feature/new-feature
   ```

2. **Make changes and test**
   ```bash
   # Modify code
   ./neuropulse-x6 -input test.txt -compression 0.5
   ```

3. **Commit with clear message**
   ```bash
   git add -A
   git commit -m "feat: Add new feature description
   
   - Detailed change 1
   - Detailed change 2
   - Related to issue #XX"
   ```

4. **Push and create PR**
   ```bash
   git push origin feature/new-feature
   ```

---

## Commit Message Format

Use conventional commits:

```
type: subject

body

footer
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Code style (no logic change)
- `refactor`: Code reorganization
- `perf`: Performance improvement
- `test`: Test addition/modification

Example:
```
feat: Improve humanization with synonym replacement

- Add synonyms database
- Implement context-aware replacement
- Preserve mathematical expressions during paraphrasing

Closes #42
```

---

## Performance Guidelines

When optimizing code:

1. **Profile before optimizing**
   - Use `pprof` to identify bottlenecks
   - Focus on hot paths

2. **Measure impact**
   - Time the change
   - Ensure improvement > 10% before committing

3. **Don't sacrifice readability**
   - Performance must not compromise code clarity
   - Add comments for optimization rationale

Example benchmark:
```bash
# Create a large test file
yes "$(cat sample_text.txt)" | head -100 > large_text.txt

# Time the execution
time ./neuropulse-x6 -input large_text.txt -compression 0.5
```

---

## Documentation

Update documentation when:
- Adding new features
- Changing behavior
- Modifying API

Files to update:
- `README.md` - User-facing features
- Comments in `main.go` - Technical details
- New `docs/FEATURE_NAME.md` if major

---

## Questions?

See `README.md` for:
- Architecture overview
- Usage examples
- Feature list
- Theory behind T.R.A.

---

## Code of Conduct

- Be respectful and inclusive
- Provide constructive feedback
- Focus on improving the project
- No harassment or discrimination

---

**Thank you for contributing to Neuropulse X6! 🚀**
