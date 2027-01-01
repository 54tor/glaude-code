// gld sert assets/<nom>.gz aux navigateurs qui acceptent gzip (routes_static.go) : ces fichiers sont produits ici, une fois par build.
import { readdirSync, readFileSync, writeFileSync } from "node:fs"
import { join } from "node:path"
import { constants, gzipSync } from "node:zlib"

// En dessous, l'en-tête gzip annule le gain.
const MIN_BYTES = 1024
const assetsDir = join(process.argv[2] ?? "dist", "assets")

let fileCount = 0
let rawBytes = 0
let compressedBytes = 0
for (const fileName of readdirSync(assetsDir)) {
  if (!/\.(js|css)$/.test(fileName)) continue
  const rawContent = readFileSync(join(assetsDir, fileName))
  if (rawContent.length < MIN_BYTES) continue
  const compressedContent = gzipSync(rawContent, {
    level: constants.Z_BEST_COMPRESSION,
  })
  writeFileSync(join(assetsDir, fileName + ".gz"), compressedContent)
  fileCount++
  rawBytes += rawContent.length
  compressedBytes += compressedContent.length
}
console.log(
  `precompress : ${fileCount} fichiers, ${rawBytes} o → ${compressedBytes} o`
)
