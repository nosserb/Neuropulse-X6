# 🎯 Neuropulse X6 - Templates System Guide

## Overview

Le système de **Templates** permet de contrôler la **structure et le format** du résumé généré. Chaque template force une organisation spécifique du contenu pour mieux répondre à différents besoins d'utilisation.

---

## 📋 Templates Disponibles

### 1. **NARRATIVE** (Défaut - Recommandé)
- **Description**: Résumé fluide avec intro, corps synthétisé et conclusion
- **Utilisation**: Lecture naturelle, articles, rapports généraux
- **Structure**: 
  - Ouverture contextuelle
  - Corps synthétisé avec connecteurs naturels
  - Conclusion intelligente
- **Commande**:
```bash
./neuropulse-x6 -input document.txt -compression 0.5 -template narrative
```
- **Résultat**:
```
At its core, the discussion around [topic] reveals

The development of artificial intelligence has revolutionized modern technology. 
Additionally, researchers discovered that machine learning enables systems to 
adapt and improve from experience. Moreover, this advancement comes with 
significant ethical concerns.

In essence, the evidence points toward a clear resolution.
```

---

### 2. **BULLET-POINTS**
- **Description**: Listes à puces des points clés (5 max)
- **Utilisation**: Résumés rapides, slides, points clés
- **Format**: Chaque point sur sa propre ligne avec "•"
- **Commande**:
```bash
./neuropulse-x6 -input document.txt -compression 0.6 -template bullet-points
```
- **Résultat**:
```
• The development of artificial intelligence has revolutionized modern technology
• Researchers discovered that machine learning enables systems to adapt
• Critics argue that AI raises questions about privacy and autonomy
• This advancement comes with significant ethical concerns
• Companies continue investing in AI for competitive advantages
```

---

### 3. **EXECUTIVE**
- **Description**: Synthèse exécutive (intro + 3 bullets + conclusion)
- **Utilisation**: Résumés pour dirigeants, rapports professionnels
- **Structure**:
  - Synthèse d'ouverture (1 ligne)
  - 3 points clés en puces
  - Conclusion professionnelle
- **Commande**:
```bash
./neuropulse-x6 -input document.txt -compression 0.6 -template executive
```
- **Résultat**:
```
At its core, the discussion around technology reveals

• The development of artificial intelligence has revolutionized modern technology
• Researchers discovered that machine learning enables systems to adapt
• Critics argue that AI raises questions about privacy and autonomy

In essence, the evidence points toward a clear resolution.
```

---

### 4. **THEMATIC**
- **Description**: Organisation par thèmes (4 thèmes max)
- **Utilisation**: Documents complexes, multiples sujets
- **Structure**: 
  - Identification des thèmes principaux
  - 2 points par thème
  - En-tête avec emoji thématique
- **Commande**:
```bash
./neuropulse-x6 -input document.txt -compression 0.6 -template thematic
```
- **Résultat**:
```
🎯 THEMATIC SUMMARY
──────────────────────────────

📍 ARTIFICIAL INTELLIGENCE
  • The development of AI has revolutionized modern technology
  • Machine learning enables systems to adapt and improve

📍 ETHICAL CONCERNS
  • AI deployment raises questions about privacy and autonomy
  • Society must balance innovation with ethical safeguards

📍 TECHNOLOGY
  • The technology continues to evolve rapidly
  • Companies continue investing in AI
```

---

### 5. **CHRONOLOGICAL**
- **Description**: Résumé narratif préservant l'ordre des idées
- **Utilisation**: Histoires, procédures, chronologies
- **Format**: 
  - En-tête "NARRATIVE SUMMARY"
  - Points en ordre de pertinence
  - Conclusion
- **Commande**:
```bash
./neuropulse-x6 -input document.txt -compression 0.6 -template chronological
```
- **Résultat**:
```
📅 NARRATIVE SUMMARY
──────────────────────────────

The development of artificial intelligence has revolutionized modern technology. 
Researchers discovered that machine learning enables systems to adapt and improve 
from experience. However, this advancement comes with significant ethical concerns. 
Critics argue that AI raises questions about privacy and autonomy.

In essence, the evidence points toward a clear resolution.
```

---

## 🎛️ Combinaisons Recommandées

### Par Type de Document

| Document | Compression | Template | Utilité |
|----------|-------------|----------|---------|
| **Article technique** | 0.4-0.5 | narrative | Compréhension complète |
| **Rapport court** | 0.5-0.6 | executive | Pour dirigeants |
| **Livre/Roman** | 0.6-0.7 | narrative | Résumé complet |
| **Journal/News** | 0.7 | bullet-points | Points clés rapides |
| **Document complexe** | 0.5 | thematic | Par sujet/thème |
| **Procédure/Tutoriel** | 0.4 | chronological | Ordre étapes |
| **Présentation** | 0.8 | bullet-points | Slides rapides |

---

## 💡 Exemples de Commandes

### Résumé rapide (très court)
```bash
./neuropulse-x6 -input harry_potter.txt -compression 0.8 -template bullet-points
```

### Résumé détaillé
```bash
./neuropulse-x6 -input article.txt -compression 0.3 -template narrative
```

### Résumé thématique avec JSON
```bash
./neuropulse-x6 -input complex_doc.txt -compression 0.6 -template thematic -json
```

### Rapport exécutif
```bash
./neuropulse-x6 -input rapport.txt -compression 0.5 -template executive -stats
```

### Sans statistiques (juste résumé)
```bash
./neuropulse-x6 -input text.txt -template narrative -stats=false
```

---

## 🔧 Configuration Avancée

Les templates utilisent des **contraintes de structure** internes:

```go
config := SummaryConfig{
    Mode:              "abstractive",
    Compression:       0.5,
    Template:          "executive",
    ForceBullets:      true,      // Pour bullet-points et executive
    MaxBullets:        5,         // Nombre max de points
    IntroLength:       0.2,       // 20% du résumé
    BodyLength:        0.7,       // 70% du résumé
    ConclusionLength:  0.1,       // 10% du résumé
    SeparateParagraph: true,      // Paragraphes séparés
}
```

---

## 📊 Comprendre les Résultats

### Score d'Importance (dans le résumé)
1. **Concepts clés** (40%) - Mots importants
2. **Position dans le texte** (25%) - Phrases principales
3. **Sentiment** (20%) - Charge émotionnelle
4. **Longueur** (15%) - Équilibre richesse

### Sélection de Sentences
- Les templates sélectionnent les phrases selon leur **score combiné**
- Les **connecteurs naturels** sont ajoutés automatiquement
- Les **conclusions** sont générées intelligemment selon le sentiment

---

## ✨ Particularités du Système

✅ **Propres mots** - Pas de simple compression
✅ **Connecteurs naturels** - Furthermore, Additionally, Moreover, etc.
✅ **Sentiment-aware** - Conclusions adaptées au ton
✅ **Multi-template** - 5 formats différents
✅ **Extraction sémantique** - Concepts abstraits détectés
✅ **Vecteurs 11D** - Représentation sémantique complète
✅ **Analyse de causalité** - Relations entre phrases

---

## 🚀 Cas d'Utilisation Concrets

### 1. Résumer Harry Potter (400 pages)
```bash
./neuropulse-x6 -input harry_potter.txt -compression 0.7 -template narrative
```
→ Résumé narratif de ~50 pages

### 2. Points clés d'un article scientifique
```bash
./neuropulse-x6 -input paper.txt -compression 0.8 -template bullet-points
```
→ 5 points clés majeurs

### 3. Rapport pour CEO
```bash
./neuropulse-x6 -input annual_report.txt -compression 0.5 -template executive
```
→ 1 ligne + 3 points + conclusion

### 4. Analyse thématique d'un document
```bash
./neuropulse-x6 -input document.txt -compression 0.6 -template thematic
```
→ 4 thèmes avec points sous chacun

### 5. Automatisation (format JSON)
```bash
./neuropulse-x6 -input article.txt -compression 0.5 -template narrative -json
```
→ Sortie JSON structurée pour traitement

---

## 🎯 Choisir le Bon Template

| Je veux... | Template | Compression |
|-----------|----------|------------|
| Lire une version courte | narrative | 0.4-0.5 |
| Points rapides | bullet-points | 0.7-0.8 |
| Présentation executive | executive | 0.5-0.6 |
| Organiser par sujets | thematic | 0.5-0.6 |
| Conserver l'ordre | chronological | 0.4-0.5 |

---

## 📝 Notes

- Les **templates** ne changent pas l'algorithme de résumé, seulement le **format**
- Les **connecteurs** sont choisis intelligemment selon le contenu
- Les **conclusions** s'adaptent au sentiment du texte (négatif/positif/neutre)
- Le **JSON** inclut un champ `template_type` pour traçabilité
