import { writeFileSync } from 'node:fs';

writeFileSync(new URL('../build/.gitkeep', import.meta.url), '');
