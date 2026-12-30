import { ApiError } from './api'

/**
 * Crops a picture to a small square and returns it as base64 JPEG. Drawing it
 * anew also drops metadata such as the location.
 */
export async function toAvatar(file: File) {
  const picture = await createImageBitmap(file).catch(() => {
    throw new ApiError('invalid_image')
  })
  const size = 256
  const side = Math.min(picture.width, picture.height)
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = size
  const context = canvas.getContext('2d')!
  context.fillStyle = 'white' // JPEG has no transparency
  context.fillRect(0, 0, size, size)
  context.imageSmoothingQuality = 'high'
  context.drawImage(picture, (picture.width - side) / 2, (picture.height - side) / 2, side, side, 0, 0, size, size)
  return canvas.toDataURL('image/jpeg', 0.8).split(',')[1]
}
