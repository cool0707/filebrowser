async function toPng(src: string): Promise<Blob> {
  const response = await fetch(src);
  if (!response.ok) throw new Error(`could not load the image: ${response.status}`);
  const image = await response.blob();
  if (image.type === "image/png") return image;
  const bitmap = await createImageBitmap(image);
  try {
    const canvas = document.createElement("canvas");
    canvas.width = bitmap.width;
    canvas.height = bitmap.height;
    canvas.getContext("2d")?.drawImage(bitmap, 0, 0);
    return await new Promise((resolve, reject) => {
      canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("the image could not be encoded"))), "image/png");
    });
  } finally {
    bitmap.close();
  }
}

/**
 * Copies a picture as PNG, the only type all browsers take. Call it directly from a click:
 * Safari refuses once something was awaited. Throws without HTTPS, where there is no clipboard.
 */
export async function copyImage(src: string): Promise<void> {
  if (!navigator.clipboard?.write || typeof ClipboardItem === "undefined") {
    throw new Error("this browser cannot copy images here");
  }
  await navigator.clipboard.write([new ClipboardItem({ "image/png": toPng(src) })]);
}
