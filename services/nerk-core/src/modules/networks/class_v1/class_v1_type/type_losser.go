package class_v1_type

// https://developers.google.com/machine-learning/glossary#loss
// https://developers.google.com/machine-learning/glossary#loss-function

type Losser interface {
	ComputeLoss(layerOutput, layerTruth *Layer) Loss
}
