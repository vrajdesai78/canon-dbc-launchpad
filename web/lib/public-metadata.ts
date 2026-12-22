import { api } from "./chain"

// Match the API's raw CIDv1 encoding, including the SHA-256 multihash header.
async function contentID(data: ArrayBuffer) {
  const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", data))
  const alphabet = "abcdefghijklmnopqrstuvwxyz234567"
  let result = "b",
    bits = 0,
    value = 0
  for (const byte of [1, 0x55, 0x12, 32, ...digest]) {
    value = (value << 8) | byte
    bits += 8
    while (bits >= 5) {
      bits -= 5
      result += alphabet[(value >>> bits) & 31]
    }
  }
  if (bits) result += alphabet[(value << (5 - bits)) & 31]
  return result
}

async function publicAsset(
  prefix: string,
  uri: string,
  kind: string,
  limit: number
) {
  const id = uri.slice(prefix.length)
  if (!uri.startsWith(prefix) || !/^bafkrei[a-z2-7]{52}$/.test(id))
    throw Error("Invalid public URL.")
  const response = await fetch(uri, {
    credentials: "omit",
    redirect: "error",
    cache: "no-store",
    signal: AbortSignal.timeout(8000),
  })
  if (
    response.status !== 200 ||
    response.headers.get("content-type")?.split(";")[0].trim().toLowerCase() !==
      kind
  )
    throw Error("Invalid asset response.")
  const data = await response.arrayBuffer()
  if (data.byteLength > limit || (await contentID(data)) !== id)
    throw Error("Asset changed.")
  return data
}

export async function checkArtwork(
  uri: string,
  name: string,
  symbol: string,
  expectedImage?: string
) {
  const { origin } = await api<{ origin: string }>(
    "metadata",
    undefined,
    AbortSignal.timeout(8000)
  )
  if (!origin || !origin.startsWith("https://"))
    throw Error("Public artwork hosting is unavailable. Try again later.")
  const prefix = origin + "/api/assets/"
  if (!uri.startsWith(prefix))
    throw Error(
      "This draft needs public Canon metadata. Start over and upload the image again."
    )
  try {
    const data = await publicAsset(prefix, uri, "application/json", 32 << 10)
    const doc = JSON.parse(new TextDecoder().decode(data))
    if (
      doc.name !== name ||
      doc.symbol !== symbol ||
      (expectedImage !== undefined && doc.image !== expectedImage)
    )
      throw Error("Token details changed.")
    const picture = await publicAsset(prefix, doc.image, "image/jpeg", 1 << 20)
    const bitmap = await createImageBitmap(
      new Blob([picture], { type: "image/jpeg" })
    )
    try {
      if (bitmap.width !== bitmap.height || bitmap.width > 1024)
        throw Error("Invalid image size.")
    } finally {
      bitmap.close()
    }
  } catch {
    throw Error(
      "Couldn’t verify the public token details and image. Try again before signing."
    )
  }
}
