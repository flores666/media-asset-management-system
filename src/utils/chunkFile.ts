export function getTotalParts(fileSize: number, chunkSize: number): number {
  if (fileSize <= 0) {
    return 0;
  }
  return Math.ceil(fileSize / chunkSize);
}

export function getChunkByPartNumber(
  file: File,
  chunkSize: number,
  partNumber: number,
): Blob {
  const start = (partNumber - 1) * chunkSize;
  const end = Math.min(start + chunkSize, file.size);
  return file.slice(start, end);
}
