// Keep the repository guides readable on their own and add Starlight metadata at build time.
import { copyFile, mkdir, readFile, writeFile } from 'node:fs/promises';

await copyFile('../frontend/static/favicon.svg', 'public/favicon.svg');
const output = 'src/content/docs';
await mkdir(output, { recursive: true });
for (const slug of ['api', 'architecture', 'authorization', 'database', 'deployment', 'realtime']) {
  const [heading, ...lines] = (await readFile(slug + '.md', 'utf8')).split('\n');
  const title = JSON.stringify(heading.replace(/^# /, ''));
  const body = lines.join('\n')
    .replace(/\]\(\.\.\//g, '](https://github.com/bretren/PidanChat/blob/main/')
    .replace(/\]\(([\w-]+)\.md\)/g, '](/docs/$1/)');
  await writeFile(output + '/' + slug + '.md', '---\ntitle: ' + title + '\n---\n' + body);
}
