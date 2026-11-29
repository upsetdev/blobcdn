import express, { Request, Response, NextFunction } from 'express';
import path from 'path';
import { getApp } from './app';

const app = express();
const port: number = parseInt(process.env.PORT || '3000', 10);

app.disable('x-powered-by');

// Serve Next.js build assets (/_next/*)
app.use('/_next', express.static(path.join(__dirname, '../web/out/_next')));

// Serve static files (e.g., from /public)
app.use('/img', express.static(path.join(__dirname, '../web/out/img')));
app.use(
  '/favicon.ico',
  express.static(path.join(__dirname, '../web/out/favicon.ico')),
);
app.use(
  '/robots.txt',
  express.static(path.join(__dirname, '../web/out/robots.txt')),
);

// Redirect blobcdn.fly.dev → blobcdn.com
app.use((req: Request, res: Response, next: NextFunction) => {
  if (req.hostname === 'blobcdn.fly.dev') {
    return res.redirect(301, 'https://blobcdn.com' + req.originalUrl);
  }
  next();
});

// Serve main HTML (Next.js exported pages)
app.get('/', (req: Request, res: Response) => {
  res.sendFile(path.join(__dirname, '../web/out', 'index.html'));
});

// Serve blob endpoint
app.get('/blob.svg', getApp);

// Catch-all for other exported Next.js pages
app.get('*', (req: Request, res: Response) => {
  res.sendFile(
    path.join(__dirname, '../web/out', req.path, 'index.html'),
    (err) => {
      if (err) {
        res.status(404).sendFile(path.join(__dirname, '../out', '404.html'));
      }
    },
  );
});

// Start server
app.listen(port, () => {
  console.log(`BlobCDN listening at http://localhost:${port}`);
});
