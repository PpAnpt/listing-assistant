import { useEffect, useRef } from 'react'

export function PhotoPreview({ file, className }: { file: File; className?: string }) {
  const ref = useRef<HTMLImageElement>(null)

  // The cleanup revokes the old URL when the photo changes or the preview goes away.
  useEffect(() => {
    const url = URL.createObjectURL(file)
    if (ref.current) ref.current.src = url
    return () => URL.revokeObjectURL(url)
  }, [file])

  return <img ref={ref} className={className} alt="Preview of the selected photo" />
}
