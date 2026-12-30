import { ApiError } from './api'

type Area = [x: number, y: number, width: number, height: number]

async function open(file: File) {
  return createImageBitmap(file).catch(() => {
    throw new ApiError('invalid_image')
  })
}

/** Draws a picture anew, which also drops metadata such as the location. */
function draw(picture: ImageBitmap, area: Area, width: number, height: number) {
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const context = canvas.getContext('2d')!
  context.fillStyle = 'white' // JPEG has no transparency
  context.fillRect(0, 0, width, height)
  context.imageSmoothingQuality = 'high'
  context.drawImage(picture, ...area, 0, 0, width, height)
  return canvas
}

const toBase64 = (canvas: HTMLCanvasElement, quality: number) =>
  canvas.toDataURL('image/jpeg', quality).split(',')[1] ?? ''

/** Crops a picture to a small square and returns it as base64 JPEG. */
export async function toAvatar(file: File) {
  const picture = await open(file)
  const side = Math.min(picture.width, picture.height)
  const area: Area = [(picture.width - side) / 2, (picture.height - side) / 2, side, side]
  return toBase64(draw(picture, area, 256, 256), 0.8)
}

/** Shrinks a picture to what the server accepts, see internal/domain/entry.go. */
export async function toPhoto(file: File) {
  const picture = await open(file)
  const scale = Math.min(1, 1600 / Math.max(picture.width, picture.height))
  const size = (length: number) => Math.max(1, Math.round(length * scale))
  const canvas = draw(picture, [0, 0, picture.width, picture.height], size(picture.width), size(picture.height))
  const maxLength = (4 / 3) * 2 ** 20 // 1 MiB as base64
  return [0.8, 0.6].map((q) => toBase64(canvas, q)).find((image) => image.length <= maxLength) ?? toBase64(canvas, 0.4)
}
