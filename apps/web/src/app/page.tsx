export default function HomePage() {
  return (
    <main style={{ maxWidth: "48rem", margin: "3rem auto", padding: "0 1.25rem" }}>
      <article className="zine-card">
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: "1rem" }}>
          <span className="rubber-stamp">Tier 0 · Local WASM · Zero Server PII</span>
          <code style={{ fontSize: "0.8rem" }}>v0.1.0-alpha</code>
        </div>
        <h1 style={{ fontSize: "2.25rem", marginTop: "1rem", marginBottom: "0.5rem" }}>
          Kenri (権利)
        </h1>
        <p style={{ fontSize: "1.05rem", marginBottom: "1.25rem" }}>
          Find out which scholarships, grants, and benefits you qualify for — with every
          decision traced to a cited legal clause, computed entirely on your own device.
        </p>
        <div style={{ display: "flex", gap: "0.75rem", flexWrap: "wrap" }}>
          <button type="button" className="zine-button">
            Check Synthetic Example Scheme
          </button>
        </div>
        <p style={{ marginTop: "1.25rem", fontSize: "0.85rem", opacity: 0.85 }}>
          Note: &ldquo;Eligible&rdquo; means you meet published machine-checkable criteria, never a guarantee of approval.
        </p>
      </article>
    </main>
  );
}
