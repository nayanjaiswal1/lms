// Package canonical is the schema authority for the canonical course model
// (lessons, quizzes, labs, recipes, ids, validation) that content bundles
// decode into. The bundle reader and the SQL generator depend on this
// package, so it stays a leaf: no
// imports of other backend domain packages, content-agnostic (no
// Kubernetes-specific logic).
package canonical
