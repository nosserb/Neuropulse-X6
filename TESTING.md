# Testing Guide for Neuropulse X6-V1.0.0

## Quick Start Test

```bash
# 1. Create test file
cat > test_short.txt << 'EOF'
Machine learning is a subset of artificial intelligence that focuses on enabling computers to learn from data without being explicitly programmed. Deep learning networks use multiple layers of artificial neurons to process information. These systems have achieved remarkable success in image recognition, natural language processing, and many other domains.
EOF

# 2. Run basic test
./neuropulse-x6 -input test_short.txt -compression 0.5

# Expected output: Summary with ~50% reduction in length
```

## Compression Ratio Tests

### Minimal Compression (0.1)
```bash
./neuropulse-x6 -input test_short.txt -compression 0.1
```
**Expected**: Only most critical sentences retained, very short summary

### Moderate Compression (0.5)
```bash
./neuropulse-x6 -input test_short.txt -compression 0.5
```
**Expected**: Balanced summary with good concept coverage

### Aggressive Compression (0.8)
```bash
./neuropulse-x6 -input test_short.txt -compression 0.8
```
**Expected**: Heavily paraphrased, may use more sophisticated vocabulary

## Mode Tests

### Extractive Mode
```bash
./neuropulse-x6 -input test_short.txt -mode extractive -compression 0.5
```
**Expected**: Uses original sentences from source text

### Abstractive Mode
```bash
./neuropulse-x6 -input test_short.txt -mode abstractive -compression 0.5
```
**Expected**: Paraphrased sentences with different wording

### Auto Mode
```bash
./neuropulse-x6 -input test_short.txt -mode auto -compression 0.5
```
**Expected**: Selects best mode based on compression ratio

## Output Format Tests

### JSON Output
```bash
./neuropulse-x6 -input test_short.txt -json | jq .
```
**Expected**: Structured JSON with all metrics

### Statistics Display
```bash
./neuropulse-x6 -input test_short.txt -stats
```
**Expected**: Full statistics output

```bash
./neuropulse-x6 -input test_short.txt -stats=false
```
**Expected**: Only summary, no statistics

## Sentiment Analysis Tests

### Positive Text
```bash
cat > positive.txt << 'EOF'
The new AI system is absolutely brilliant and amazing. It demonstrates excellent performance with remarkable improvements. The results are outstanding and impressively superior.
EOF

./neuropulse-x6 -input positive.txt -json | jq .sentiment
```
**Expected**: "positive"

### Negative Text
```bash
cat > negative.txt << 'EOF'
The system is terrible and problematic with awful performance. It demonstrates poor results and weak efficiency. The failures are concerning and questionable.
EOF

./neuropulse-x6 -input negative.txt -json | jq .sentiment
```
**Expected**: "negative"

### Neutral Text
```bash
cat > neutral.txt << 'EOF'
The system processes data. It analyzes information. The results are calculated.
EOF

./neuropulse-x6 -input neutral.txt -json | jq .sentiment
```
**Expected**: "neutral"

## Mathematical Expression Tests

```bash
cat > math.txt << 'EOF'
The function f(x) = x² + 2x + 1 can be factored as (x+1)². The sum of two numbers can be written as a + b. Integration is denoted as ∫f(x)dx.
EOF

./neuropulse-x6 -input math.txt -compression 0.5
```
**Expected**: Mathematical expressions preserved in summary

## Large Document Test

```bash
# Create a 5000-word test
cat > large_test.txt << 'EOF'
[Generate or copy a large document here]
EOF

# Time the execution
time ./neuropulse-x6 -input large_test.txt -compression 0.5

# Expected: Should complete in < 100ms
```

## Performance Benchmarks

### Baseline Test (750 characters)
```bash
time ./neuropulse-x6 -input sample_text.txt -compression 0.5
```

### Medium Document (5000 characters)
```bash
time ./neuropulse-x6 -input document.txt -compression 0.5
```

### Large Document (50000 characters)
```bash
time ./neuropulse-x6 -input book_chapter.txt -compression 0.5
```

## Error Handling Tests

### Invalid Compression Ratio
```bash
./neuropulse-x6 -input test.txt -compression 1.5
```
**Expected**: Error message "Compression ratio must be between 0.1 and 0.9"

### Missing Input
```bash
./neuropulse-x6
```
**Expected**: Error message "No input text provided"

### Invalid File
```bash
./neuropulse-x6 -input nonexistent.txt
```
**Expected**: Error message about file not found

## Automated Testing

### Run all tests
```bash
#!/bin/bash

# Create test file
echo "AI is revolutionizing technology. Machine learning enables systems to learn from data." > test.txt

# Test 1: Basic functionality
echo "Test 1: Basic functionality"
./neuropulse-x6 -input test.txt -compression 0.5

# Test 2: Different compressions
for ratio in 0.2 0.5 0.8; do
    echo "Test 2: Compression $ratio"
    ./neuropulse-x6 -input test.txt -compression $ratio
done

# Test 3: JSON output
echo "Test 3: JSON output"
./neuropulse-x6 -input test.txt -json | jq .

# Clean up
rm test.txt
```

## Validation Checklist

- [ ] Program compiles without errors
- [ ] Basic summarization works
- [ ] Compression ratios affect output length
- [ ] Different modes produce different results
- [ ] JSON output is valid
- [ ] Statistics are calculated correctly
- [ ] Sentiment analysis identifies polarity
- [ ] Math expressions are detected
- [ ] Error handling works for invalid inputs
- [ ] Performance is acceptable (< 1 second for typical documents)

## Known Issues

### Issue 1: Very short documents
**Workaround**: Increase compression ratio

### Issue 2: Documents with no stopwords
**Workaround**: Use different text or add custom stopwords

### Issue 3: Heavy mathematical content
**Workaround**: Ensure math is in standard notation

---

## Contributing Tests

To add a new test:

1. Create a test file in `/tests/` directory
2. Document expected output
3. Include both positive and edge cases
4. Update this guide

Example:
```bash
# tests/test_french.sh
echo "Test: French language support"
cat > french.txt << 'EOF'
L'intelligence artificielle révolutionne la technologie moderne.
EOF
./neuropulse-x6 -input french.txt -compression 0.5
```

---

**Last Updated**: May 14, 2026
**Maintained By**: Neuropulse Team
