import Link from 'next/link';

export default function Home() {
  return (
    <main style={{ padding: '64px 24px', maxWidth: 960, margin: '0 auto' }}>
      <section
        style={{
          background: 'rgba(255,255,255,0.8)',
          backdropFilter: 'blur(12px)',
          border: '1px solid rgba(16,17,20,0.08)',
          borderRadius: 24,
          padding: 40,
          boxShadow: '0 24px 80px rgba(16,17,20,0.08)',
        }}
      >
        <p style={{ marginBottom: 12, letterSpacing: '0.18em', textTransform: 'uppercase', fontSize: 12 }}>
          WMS
        </p>
        <h1 style={{ fontSize: 'clamp(2.4rem, 4vw, 4.5rem)', lineHeight: 1.05, margin: 0 }}>
          Warehouse operations scaffolded for speed and type safety.
        </h1>
        <p style={{ fontSize: 18, lineHeight: 1.6, maxWidth: 680, marginTop: 16 }}>
          This is the starter shell for the WMS frontend. The app is set up for Next.js 16.2.x,
          Bun, Mantine, React Query, and future orval-generated API hooks.
        </p>
        <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', marginTop: 28 }}>
          <Link
            href="/login"
            style={{
              background: '#101114',
              color: '#fff',
              padding: '12px 18px',
              borderRadius: 999,
              fontWeight: 600,
            }}
          >
            Go to login
          </Link>
          <Link
            href="/dashboard"
            style={{
              background: '#fff',
              color: '#101114',
              padding: '12px 18px',
              borderRadius: 999,
              fontWeight: 600,
              border: '1px solid rgba(16,17,20,0.12)',
            }}
          >
            Open dashboard
          </Link>
        </div>
      </section>
    </main>
  );
}
