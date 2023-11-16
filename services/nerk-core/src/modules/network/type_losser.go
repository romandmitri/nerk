package network

// https://developers.google.com/machine-learning/glossary#loss
// https://developers.google.com/machine-learning/glossary#loss-function

type Losser interface {
	ComputeLoss(layerOutput, layerTruth *Layer) Value
}
