# Intégration IA-ATOMIQUE avec Secaucon-Go

## Vue d'ensemble

L'IA-ATOMIQUE a été adaptée pour intégrer le système de caméra de sécurité **secaucon-go**. Ce document explique comment les deux systèmes communiquent et s'enrichissent mutuellement.

## Architecture d'intégration

```
┌─────────────────────────────────────────────────────────────┐
│                    SECAUCON-GO                              │
│         Système de caméra de sécurité                       │
├─────────────────────────────────────────────────────────────┤
│  • Reconnaissance faciale (Face Detection)                  │
│  • Détection de squelette (Pose Estimation)                │
│  • Analyse d'activité (Walking, Standing, Raising hand)    │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       │ ProcessCameraFrame()
                       │ VisionEvents
                       ▼
┌─────────────────────────────────────────────────────────────┐
│       SECURITY CAMERA INTEGRATION MODULE                    │
│   (secaucon-go/atomic_integration.go)                       │
├─────────────────────────────────────────────────────────────┤
│  • Conversion des données de caméra                         │
│  • Normalisation des scores de confiance                    │
│  • Création d'événements de vision (VisionEvent)            │
│  • Export JSON pour l'IA atomique                           │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       │ ExportToAtomicAI()
                       │ JSON Vision Data
                       ▼
┌─────────────────────────────────────────────────────────────┐
│          IA-ATOMIQUE (database/)                            │
├─────────────────────────────────────────────────────────────┤
│  • VisionAnalyzer (security_vision_bridge.go)              │
│  • Injection dans neurones (Catégorie 40-42)                │
│  • Apprentissage à partir de patterns de sécurité           │
│  • Génération de rapports de sécurité                       │
└─────────────────────────────────────────────────────────────┘
```

## Modules créés

### 1. `secaucon-go/atomic_integration.go`
Module principal d'intégration côté caméra.

**Classes principales:**
- `SecurityCameraIntegration` : Gère la connexion avec l'IA atomique
- `VisionEvent` : Représente un événement détecté (face ou squelette)

**Fonctions clés:**
```go
// Active/désactive l'intégration
EnableIntegration()
DisableIntegration()

// Traite une frame de caméra
ProcessCameraFrame(frame *gocv.Mat, faceResults []RecognizedFace, skeletonPositions []SkeletonPoints)

// Récupère le statut
GetIntegrationStatus()
GetRecognitionReport()
```

### 2. `database/security_vision_bridge.go`
Pont de communication entre secaucon-go et l'IA atomique.

**Classes principales:**
- `SecurityVisionBridge` : Connecte les deux systèmes
- `VisionAnalyzer` : Analyse les données de vision
- `FaceDetection` / `SkeletonDetection` : Structures de données

**Fonctions clés:**
```go
// Connexion
Connect()
Disconnect()

// Traitement des données
ProcessFaceDetection(faceID, personName, confidence, isKnown)
ProcessActivityDetection(skeletonID, activity, confidence)

// Injection dans l'IA
InjectPatternToNeurons()
LinkSecurityKnowledgeToContext()

// Rapports
GetSecurityReport()
GetBridgeStats()
```

## Catégories de neurones

L'intégration utilise des catégories dédiées:

- **Catégorie 40** : Reconnaissance faciale
  - Un neurone par visage reconnu
  - Valeur = nombre de détections × 5

- **Catégorie 41** : Détection de squelette (Pose)
  - Un neurone par activité détectée
  - Valeur = nombre de détections × 3

- **Catégorie 42** : Patterns de sécurité
  - Patterns composites combinant faces et activités

## Flux de traitement

### 1. Capture vidéo
```
Caméra → CameraManager.loop() → frame
```

### 2. Reconnaissance faciale
```
frame → DetectFaces() → RecognizedFace[]
                ↓
        DrawFaceRectangles()
                ↓
        ProcessCameraFrame() [intégration]
```

### 3. Détection de squelette
```
frame → drawSkeleton() → SkeletonPoints[]
              ↓
        analyzeActivity()
              ↓
        ProcessCameraFrame() [intégration]
```

### 4. Envoi à l'IA atomique
```
VisionEvents → ExportToAtomicAI() → JSON file
                      ↓
        database/vision_data/*.json
                      ↓
        SecurityVisionBridge processes
                      ↓
        Neurones mis à jour (catégories 40-42)
```

## Utilisation dans le code

### Activation de l'intégration (main.go)

```go
// Initialiser l'intégration globale
InitGlobalIntegration(atomicDataDir)

// Dans la boucle caméra
if GlobalSecurityIntegration != nil {
    GlobalSecurityIntegration.ProcessCameraFrame(&frame, recogs, skeletons)
}
```

### Interface utilisateur (ui.go)

Des contrôles ont été ajoutés à l'UI Fyne:

```
┌─ IA-ATOMIQUE
├─ ☑ Intégration IA-ATOMIQUE
├─ ☑ Envoyer faces à l'IA
├─ ☑ Envoyer squelettes à l'IA
└─ [Statut IA] Button
```

### Récupération des données

```go
// Depuis secaucon-go
status := GlobalSecurityIntegration.GetIntegrationStatus()
report := GlobalSecurityIntegration.GetRecognitionReport()

// Depuis database
stats := database.GlobalSecurityVisionBridge.GetBridgeStats()
dbReport := database.GlobalSecurityVisionBridge.GetSecurityReport()
```

## Format des données exportées

### Structure JSON VisionEvent

```json
{
  "timestamp": "2026-02-07T14:30:45Z",
  "integration": {
    "enabled": true,
    "face_recognition_enabled": true,
    "skeleton_detection_enabled": true,
    "face_detections": 5,
    "skeleton_detections": 3,
    "queue_size": 8
  },
  "events": [
    {
      "type": "face",
      "timestamp": "2026-02-07T14:30:45Z",
      "confidence": 0.95,
      "data": {
        "name": "Alice",
        "score": 950000,
        "is_known": true,
        "rect_x": 100,
        "rect_y": 100,
        "rect_w": 150,
        "rect_h": 150
      }
    },
    {
      "type": "skeleton",
      "timestamp": "2026-02-07T14:30:45Z",
      "confidence": 0.85,
      "data": {
        "activity": "standing",
        "head_x": 320,
        "head_y": 150,
        "points": {
          "left_shoulder": [250, 200],
          "right_shoulder": [390, 200]
        }
      }
    }
  ]
}
```

## Amélioration de l'IA atomique

### Apprentissage des patterns de sécurité

L'IA atomique apprend des patterns de sécurité:

1. **Reconnaissance de personnes** : Si "Alice" est détectée N fois, son neurone gagne de la valeur
2. **Patterns d'activité** : Si "walking" est détecté M fois, crée un pattern composé
3. **Contexte sécurité** : Les événements sont liés au contexte global

### Prédiction et analyse

L'IA peut maintenant:
- Prédire la présence de personnes connues
- Analyser les patterns d'activité
- Générer des alertes basées sur les anomalies
- Créer des rapports de surveillance

## Configuration

### Variable d'environnement
```bash
export ATOMIC_DATA_DIR="/path/to/data"
```

### Fichier de configuration (config.go)
```go
type AppConfig struct {
    BaseDir         string  // Base data directory
    ProfilesDir     string  // Face profiles
    SnapshotsDir    string  // Captured images
    DetectMaxCams   int     // Max cameras to scan
}
```

## Performance

- **Temps de traitement** : ~50-100ms par frame (face + skeleton)
- **Mémoire** : ~200-500MB pour 1000 neurones + historique vision
- **Taux de confiance** : 0.75-0.95 selon la qualité vidéo

## Dépannage

### Intégration non active
```
[INTEGRATION] ✓ Intégration IA-ATOMIQUE activée pour secaucon-go
```

### Erreurs de traitement
Vérifier les logs:
```bash
grep "\[INTEGRATION\]" logs/*.log
```

### Données non sauvegardées
Vérifier le répertoire:
```bash
ls -la atomic_data/vision_data/
```

## Évolutions futures

1. **Intégration avec API REST** : Exposer les rapports via HTTP
2. **Real-time analysis** : Traitement en temps réel des événements
3. **Machine learning** : Entraîner des modèles sur les patterns
4. **Multi-caméra** : Support de plusieurs caméras simultanément
5. **Alertes intelligentes** : Système d'alerte adaptatif

## Ressources

- Documentation IA-ATOMIQUE : [ATOMIC_GENERATION.md](docs/ATOMIC_GENERATION.md)
- Code principal : `main.go`, `database/security_vision_bridge.go`
- Code caméra : `secaucon-go/atomic_integration.go`, `secaucon-go/camera.go`

---

**Statut** : ✅ Intégration complète  
**Version** : 4.1  
**Dernière mise à jour** : Février 2026
