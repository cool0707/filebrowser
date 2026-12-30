/** Longest side of images added to a memo */
export const MAX_IMAGE_SIDE = 2048;
const KEEP_BYTES = 1024 * 1024;
const QUALITY = 0.85;

/** Size that fits into MAX_IMAGE_SIDE */
export function fitImage(width: number, height: number): { width: number; height: number } {
  const scale = Math.min(1, MAX_IMAGE_SIDE / Math.max(width, height));
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) };
}

function encode(canvas: HTMLCanvasElement, type: string): Promise<Blob | null> {
  return new Promise((resolve) => {
    canvas.toBlob(resolve, type, QUALITY);
  });
}

/**
 * Makes a picture small enough for a memo. Photos are always encoded anew, which also removes
 * the place they were taken at. Throws when the browser cannot read the picture.
 */
export async function prepareMemoImage(file: Blob): Promise<Blob> {
  if (file.type === "image/gif") return file; // may be animated
  const bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
  try {
    const { width, height } = fitImage(bitmap.width, bitmap.height);
    const small = width === bitmap.width && file.size <= KEEP_BYTES;
    if (small && (file.type === "image/png" || file.type === "image/webp")) return file;
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    canvas.getContext("2d")?.drawImage(bitmap, 0, 0, width, height);
    const webp = await encode(canvas, "image/webp");
    // Safari answers with a PNG instead
    const result = webp?.type === "image/webp"
      ? webp
      : await encode(canvas, file.type === "image/png" ? "image/png" : "image/jpeg");
    if (!result) throw new Error("the image could not be encoded");
    return result;
  } finally {
    bitmap.close();
  }
}
