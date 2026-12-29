// Compress a generated PNG/JPEG art source into a web-ready RGB JPEG.
// Usage: node scripts/compress-art.cjs <input> <output.jpg> [width=900] [quality=82]
const path = require('path');
const sharp = require('sharp');

async function main() {
  const [,, input, output, widthArg, qualityArg] = process.argv;
  if (!input || !output) {
    console.error('usage: node scripts/compress-art.cjs <input> <output.jpg> [width] [quality]');
    process.exit(1);
  }
  const width = Number(widthArg) || 900;
  const quality = Number(qualityArg) || 82;
  const info = await sharp(input)
    .flatten({ background: '#f5efe2' })
    .resize({ width })
    .jpeg({ quality, mozjpeg: true })
    .toFile(output);
  console.log(`${path.basename(input)} -> ${output} ${info.width}x${info.height}`);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
