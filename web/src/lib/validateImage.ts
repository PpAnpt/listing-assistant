export const ALLOWED_TYPES = ['image/jpeg', 'image/png', 'image/webp']

export const MAX_BYTES = 5 * 1024 * 1024

/** Returns a message for the user, or null if the file can be uploaded. */
export function validateImage(file: { type: string; size: number }): string | null {
  if (!ALLOWED_TYPES.includes(file.type)) {
    return 'Choose a JPEG, PNG, or WebP image.'
  }
  if (file.size > MAX_BYTES) {
    return 'The image is larger than 5 MB.'
  }
  return null
}
