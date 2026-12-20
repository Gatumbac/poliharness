// Review states in the order a report uses them, with the labels Poli prints in
// Spanish (internal/interaction/report.go). The labels are product output, so
// they stay in Spanish on both language pages. A test compares them with the Go
// source, so they cannot drift from the product unnoticed.
export const statusOrder = ['satisfied', 'partial', 'missing', 'unverified', 'unknown'] as const;
export type ReviewStatus = (typeof statusOrder)[number];

export const statusLabels: Record<ReviewStatus, string> = {
  satisfied: '✓ Cumplido',
  partial: '◐ Parcial',
  missing: '✗ Pendiente',
  unverified: 'Sin verificar',
  unknown: 'Sin determinar',
};
