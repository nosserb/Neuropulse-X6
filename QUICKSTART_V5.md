# 🚀 Neuropulse X6 - GUIDE DE DÉMARRAGE RAPIDE (V5)

## TL;DR - Commandes Essentielles

```bash
# Résumé simple (50% compression, format narratif)
./neuropulse-x6 -input document.txt

# Résumé court avec points clés
./neuropulse-x6 -input document.txt -compression 0.7 -template bullet-points

# Résumé pour dirigeants
./neuropulse-x6 -input document.txt -template executive

# Résumé par thèmes (documents complexes)
./neuropulse-x6 -input document.txt -template thematic

# Résumé en JSON (pour automatisation)
./neuropulse-x6 -input document.txt -json
```

---

## 📋 Tous les Options

### Flags Disponibles

| Flag | Défaut | Options | Description |
|------|--------|---------|-------------|
| `-input` | "" | path | Fichier d'entrée (stdin si absent) |
| `-compression` | 0.5 | 0.1-0.9 | Taux de compression |
| `-mode` | "abstractive" | extractive, abstractive, hybrid | Mode de résumé |
| `-template` | "narrative" | narrative, bullet-points, executive, thematic, chronological | Format du résumé |
| `-json` | false | true/false | Sortie en JSON |
| `-stats` | true | true/false | Afficher statistiques |

---

## 💡 Choisir le Bon Template

### Pour **Articles et Livres**
```bash
./neuropulse-x6 -input book.txt -compression 0.5 -template narrative
```
→ Résumé narratif fluide avec intro, corps, conclusion

### Pour **Présentation/Slides**
```bash
./neuropulse-x6 -input slides.txt -compression 0.8 -template bullet-points
```
→ 5 points clés max (format bullet)

### Pour **Rapports d'Entreprise**
```bash
./neuropulse-x6 -input rapport.txt -compression 0.5 -template executive
```
→ Synthèse exécutive (intro + 3 bullets + conclusion)

### Pour **Documents Complexes** (plusieurs sujets)
```bash
./neuropulse-x6 -input complex.txt -compression 0.6 -template thematic
```
→ Organisé par 4 thèmes principaux

### Pour **Histoires/Procédures**
```bash
./neuropulse-x6 -input story.txt -compression 0.4 -template chronological
```
→ Ordre chronologique préservé

---

## 🎯 Niveaux de Compression

| Compression | Niveau | Utilité |
|-------------|--------|---------|
| **0.1-0.2** | Très détaillé | Articles techniques, notes étudiants |
| **0.3-0.4** | Moyen | Lecteurs pressés |
| **0.5-0.6** | **Standard** | ← RECOMMANDÉ pour la plupart |
| **0.7-0.8** | Court | Résumés rapides, tweets |
| **0.9** | Ultra-court | Abstracts d'une ligne |

---

## 📁 Fichiers Test Disponibles

```bash
# Court (750 chars) - AI/ML
./neuropulse-x6 -input sample_text.txt

# Moyen (773 chars) - AI ethics
./neuropulse-x6 -input long_text.txt

# Riche en concepts (800+ chars) - Justice, misère
./neuropulse-x6 -input test_book.txt
```

---

## 🔬 Cas d'Utilisation Réels

### 1. Résumer Harry Potter (7 livres = ~4000 pages)
```bash
./neuropulse-x6 -input harry_potter_complete.txt -compression 0.75 -template narrative
```
→ ~1000 pages de résumé fluide

### 2. Extraire points clés d'une présentation
```bash
./neuropulse-x6 -input presentation.txt -compression 0.8 -template bullet-points -stats=false
```
→ Affiche seulement les 5 points clés

### 3. Rapport pour CEO
```bash
./neuropulse-x6 -input annual_report.txt -compression 0.5 -template executive -json
```
→ JSON structuré, synthèse executive

### 4. Automatisation - Traiter 100 fichiers
```bash
for file in documents/*.txt; do
    ./neuropulse-x6 -input "$file" -template narrative -json > "${file%.txt}.json"
done
```

### 5. Analyse thématique d'un document
```bash
./neuropulse-x6 -input document.txt -compression 0.6 -template thematic
```
→ Structure par 4 thèmes principaux

---

## ✨ Particularités Principales

### 🧠 Algorithme Intelligent
- **Atomic Resonance Network** - 256 atomes computationnels
- **Analyse sémantique** - 11 dimensions de sens
- **Détection de causalité** - Relations entre phrases

### 📝 Génération Naturelle
- **Connecteurs intelligents** - Furthermore, Additionally, Moreover, etc.
- **Conclusions sentiment-aware** - S'adapte au ton du texte
- **Propres mots** - Pas juste compression mais vraie reformulation

### 🎛️ 5 Formats au Choix
1. **narrative** - Fluide naturel
2. **bullet-points** - Listes à puces
3. **executive** - Synthèse professionnelle
4. **thematic** - Organisé par thèmes
5. **chronological** - Ordre préservé

---

## 🚀 Optimisation

### Pour Speed
```bash
./neuropulse-x6 -input file.txt -compression 0.8 -stats=false
```
→ Moins de traitement, résultat rapide

### Pour Qualité
```bash
./neuropulse-x6 -input file.txt -compression 0.3 -template narrative
```
→ Plus de détails conservés, meilleure qualité

### Pour Automatisation
```bash
./neuropulse-x6 -input file.txt -json
```
→ Sortie structurée JSON, facile à parser

---

## 📊 Résultat Typique

### Entrée
```
765 caractères - Article sur l'IA
```

### Avec compression 50% + template narrative
```
382 caractères
- Intro contextualisée
- 3-4 phrases synthétisées
- Conclusion intelligente
- ~0ms de traitement
```

### Résultat = ~50% texte original avec vraies reformulations

---

## 🔧 Dépannage

### Le résumé est vide?
```bash
# Vérifier que le fichier n'est pas vide
wc -c input.txt

# Utiliser un fichier test
./neuropulse-x6 -input sample_text.txt
```

### Compression trop haute/basse?
```bash
# Trop court? Baisser compression
./neuropulse-x6 -input file.txt -compression 0.3

# Trop long? Augmenter compression
./neuropulse-x6 -input file.txt -compression 0.8
```

### Quel template choisir?
→ Voir tableau "Choisir le Bon Template" ci-dessus

---

## 📈 Évolution de Neuropulse X6

| Version | Améliorations |
|---------|---------------|
| V1.0.0 | Atomic Resonance Network, compression basique |
| V2.0.0 | Analyse sémantique, humanisation |
| V3.0.0 | Causalité, relations contextuelles |
| V4.0.0 | Génération abstraite (non committed) |
| **V5.0.0** | **5 Templates structurés** ← ACTUEL |

---

## ❓ FAQ

**Q: Quel template utiliser par défaut?**
A: `narrative` - C'est le plus adapté pour la plupart des cas

**Q: Quelle compression utiliser?**
A: `0.5` (50%) - C'est le bon équilibre qualité/longueur

**Q: Ça peut résumer un livre entier?**
A: Oui! Utilisez `-compression 0.7` pour obtenir un résumé d'une page

**Q: C'est vraiment du résumé ou juste compression?**
A: Vraie reformulation - le système génère avec "propres mots", pas juste sélection

**Q: Ça peut traiter des fichiers volumineux?**
A: Oui, aucune limite théorique, mais optimisé pour <10MB

---

## 🎓 Exemple Complet

```bash
# 1. Lancer le système
cd /home/student/autre\ projets/Neuropulse-X6

# 2. Test simple
./neuropulse-x6 -input sample_text.txt

# 3. Avec template
./neuropulse-x6 -input long_text.txt -template executive

# 4. Avec JSON pour script
./neuropulse-x6 -input test_book.txt -json | jq .summary

# 5. Résumé très court
./neuropulse-x6 -input document.txt -compression 0.9 -template bullet-points
```

---

**Besoin d'aide?** → Voir `TEMPLATES_GUIDE.md` pour documentation complète
