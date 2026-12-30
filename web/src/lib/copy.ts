/** Returns false if the text could not be copied. */
export async function copyText(text: string): Promise<boolean> {
  try {
    // navigator.clipboard is missing on pages that are not https or localhost.
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    return false
  }
}
