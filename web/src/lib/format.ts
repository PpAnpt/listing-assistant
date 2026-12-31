export function formatBaht(priceBaht: number): string {
  return `${priceBaht.toLocaleString('en-US')} THB`
}
