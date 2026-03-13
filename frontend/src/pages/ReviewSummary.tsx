import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { portfolioApi } from '../services/api';
import type { PortfolioSummary } from '../types';

export function ReviewSummaryPage() {
  const [periodStart, setPeriodStart] = useState('');
  const [periodEnd, setPeriodEnd] = useState('');

  // Fetch review data
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['review-export', periodStart, periodEnd],
    queryFn: async () => {
      const blob = await portfolioApi.reviewExport(
        'json',
        periodStart || undefined,
        periodEnd || undefined
      );
      const text = await blob.text();
      return JSON.parse(text) as PortfolioSummary;
    },
  });

  const handlePrint = () => {
    window.print();
  };

  if (isLoading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '50vh' }}>
        <div style={{ fontSize: '1.25rem', color: '#666' }}>Loading review summary...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div style={{ padding: '20px', textAlign: 'center' }}>
        <h2 style={{ color: '#dc2626' }}>Failed to load review summary</h2>
        <button
          onClick={() => refetch()}
          style={{
            marginTop: '20px',
            padding: '10px 20px',
            backgroundColor: '#0066cc',
            color: 'white',
            border: 'none',
            borderRadius: '6px',
            cursor: 'pointer',
          }}
        >
          Retry
        </button>
      </div>
    );
  }

  if (!data) {
    return null;
  }

  const { kpis, experiments } = data;

  // Group decisions by type for summary
  const decisionsByType: Record<string, number> = {
    stop: 0,
    continue: 0,
    standardize: 0,
    productize: 0,
  };

  experiments.forEach((exp) => {
    if (exp.latest_decision && exp.latest_decision in decisionsByType) {
      decisionsByType[exp.latest_decision]++;
    }
  });

  return (
    <div style={{ maxWidth: '1200px', margin: '0 auto', padding: '20px' }}>
      {/* Print controls - hidden during print */}
      <div className="no-print" style={{ marginBottom: '20px', display: 'flex', gap: '15px', alignItems: 'flex-end' }}>
        <div>
          <label htmlFor="period-start" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>
            Period Start
          </label>
          <input
            id="period-start"
            type="date"
            value={periodStart}
            onChange={(e) => setPeriodStart(e.target.value)}
            style={{ padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
          />
        </div>
        <div>
          <label htmlFor="period-end" style={{ display: 'block', marginBottom: '5px', fontSize: '0.9rem' }}>
            Period End
          </label>
          <input
            id="period-end"
            type="date"
            value={periodEnd}
            onChange={(e) => setPeriodEnd(e.target.value)}
            style={{ padding: '8px', border: '1px solid #ddd', borderRadius: '4px' }}
          />
        </div>
        <button
          onClick={() => refetch()}
          style={{
            padding: '8px 16px',
            backgroundColor: '#0066cc',
            color: 'white',
            border: 'none',
            borderRadius: '6px',
            cursor: 'pointer',
          }}
        >
          Update
        </button>
        <button
          onClick={handlePrint}
          style={{
            padding: '8px 16px',
            backgroundColor: '#059669',
            color: 'white',
            border: 'none',
            borderRadius: '6px',
            cursor: 'pointer',
          }}
        >
          Print / Save PDF
        </button>
      </div>

      {/* Main content - optimized for printing */}
      <div className="print-content">
        {/* Header */}
        <header style={{ marginBottom: '30px', borderBottom: '2px solid #333', paddingBottom: '15px' }}>
          <h1 style={{ fontSize: '2rem', margin: '0 0 10px 0' }}>Experiment Portfolio Review</h1>
          <div style={{ fontSize: '0.9rem', color: '#666' }}>
            Generated: {new Date(data.generated_at).toLocaleString()}
          </div>
          {(periodStart || periodEnd) && (
            <div style={{ fontSize: '0.9rem', color: '#666' }}>
              Period: {periodStart || 'Start'} to {periodEnd || 'End'}
            </div>
          )}
        </header>

        {/* KPIs Section */}
        <section style={{ marginBottom: '30px' }}>
          <h2 style={{ fontSize: '1.5rem', marginBottom: '15px', borderBottom: '1px solid #ddd', paddingBottom: '8px' }}>
            Portfolio KPIs
          </h2>
          <div
            style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
              gap: '15px',
            }}
          >
            <KPICard label="Total Experiments" value={kpis.total_experiments} />
            <KPICard label="Active Experiments" value={kpis.active_experiments} color="#059669" />
            <KPICard label="Incomplete" value={kpis.incomplete_experiments} color="#0066cc" />
            <KPICard
              label="Total Spend"
              value={`${kpis.spend_currency} ${(kpis.total_recorded_spend ?? 0).toLocaleString()}`}
              color="#7c3aed"
            />
            <KPICard label="Pending Decision" value={kpis.decision_breakdown?.pending ?? 0} color="#f59e0b" />
            <KPICard label="Stale Experiments" value={kpis.stale_experiments} color="#dc2626" />
          </div>
        </section>

        {/* Decision Summary */}
        <section style={{ marginBottom: '30px' }}>
          <h2 style={{ fontSize: '1.5rem', marginBottom: '15px', borderBottom: '1px solid #ddd', paddingBottom: '8px' }}>
            Decision Summary
          </h2>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: '15px' }}>
            <DecisionCard label="Stop" count={decisionsByType.stop} color="#dc2626" />
            <DecisionCard label="Continue" count={decisionsByType.continue} color="#0066cc" />
            <DecisionCard label="Standardize" count={decisionsByType.standardize} color="#059669" />
            <DecisionCard label="Productize" count={decisionsByType.productize} color="#7c3aed" />
          </div>
        </section>

        {/* Experiments Table */}
        <section style={{ marginBottom: '30px' }}>
          <h2 style={{ fontSize: '1.5rem', marginBottom: '15px', borderBottom: '1px solid #ddd', paddingBottom: '8px' }}>
            Experiment Summary
          </h2>
          <table
            style={{
              width: '100%',
              borderCollapse: 'collapse',
              fontSize: '0.85rem',
              border: '1px solid #ddd',
            }}
          >
            <thead>
              <tr style={{ backgroundColor: '#f3f4f6' }}>
                <th style={{ padding: '10px', textAlign: 'left', border: '1px solid #ddd' }}>Title</th>
                <th style={{ padding: '10px', textAlign: 'left', border: '1px solid #ddd' }}>Team</th>
                <th style={{ padding: '10px', textAlign: 'center', border: '1px solid #ddd' }}>Status</th>
                <th style={{ padding: '10px', textAlign: 'center', border: '1px solid #ddd' }}>Score</th>
                <th style={{ padding: '10px', textAlign: 'right', border: '1px solid #ddd' }}>Spend</th>
                <th style={{ padding: '10px', textAlign: 'center', border: '1px solid #ddd' }}>Decision</th>
                <th style={{ padding: '10px', textAlign: 'center', border: '1px solid #ddd' }}>Flags</th>
              </tr>
            </thead>
            <tbody>
              {experiments.map((exp) => (
                <tr key={exp.id} style={{ borderBottom: '1px solid #e5e7eb' }}>
                  <td style={{ padding: '8px', border: '1px solid #ddd' }}>{exp.title}</td>
                  <td style={{ padding: '8px', border: '1px solid #ddd' }}>{exp.team}</td>
                  <td style={{ padding: '8px', textAlign: 'center', border: '1px solid #ddd' }}>
                    <StatusBadge status={exp.status} />
                  </td>
                  <td style={{ padding: '8px', textAlign: 'center', border: '1px solid #ddd' }}>
                    {exp.composite_score ? exp.composite_score.toFixed(2) : '-'}
                  </td>
                  <td style={{ padding: '8px', textAlign: 'right', border: '1px solid #ddd' }}>
                    {(exp.total_spend ?? 0).toLocaleString()}
                  </td>
                  <td style={{ padding: '8px', textAlign: 'center', border: '1px solid #ddd' }}>
                    {exp.latest_decision ? (
                      <DecisionBadge decision={exp.latest_decision} />
                    ) : (
                      <span style={{ color: '#999' }}>None</span>
                    )}
                  </td>
                  <td style={{ padding: '8px', textAlign: 'center', border: '1px solid #ddd' }}>
                    <div style={{ display: 'flex', gap: '4px', justifyContent: 'center', flexWrap: 'wrap' }}>
                      {exp.is_stale && <Flag label="Stale" color="#dc2626" />}
                      {exp.is_incomplete && <Flag label="Incomplete" color="#f59e0b" />}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>

        {/* Footer */}
        <footer style={{ marginTop: '40px', paddingTop: '15px', borderTop: '1px solid #ddd', fontSize: '0.85rem', color: '#666' }}>
          <div>AI Experiment Hub - Portfolio Review</div>
          <div>Generated on {new Date().toLocaleDateString()}</div>
        </footer>
      </div>

      {/* Print styles */}
      <style>{`
        @media print {
          .no-print {
            display: none !important;
          }

          body {
            margin: 0;
            padding: 0;
          }

          .print-content {
            max-width: 100%;
            padding: 20px;
          }

          h1 {
            font-size: 1.5rem;
          }

          h2 {
            font-size: 1.2rem;
            page-break-after: avoid;
          }

          table {
            page-break-inside: auto;
          }

          tr {
            page-break-inside: avoid;
            page-break-after: auto;
          }

          thead {
            display: table-header-group;
          }

          section {
            page-break-inside: avoid;
          }
        }

        @page {
          margin: 1cm;
        }
      `}</style>
    </div>
  );
}

// KPI Card Component
function KPICard({ label, value, color = '#333' }: { label: string; value: string | number; color?: string }) {
  return (
    <div
      style={{
        padding: '15px',
        border: '1px solid #ddd',
        borderRadius: '8px',
        backgroundColor: '#fafafa',
      }}
    >
      <div style={{ fontSize: '0.85rem', color: '#666', marginBottom: '5px' }}>{label}</div>
      <div style={{ fontSize: '1.5rem', fontWeight: 'bold', color }}>{value}</div>
    </div>
  );
}

// Decision Card Component
function DecisionCard({ label, count, color }: { label: string; count: number; color: string }) {
  return (
    <div
      style={{
        padding: '15px',
        border: `2px solid ${color}`,
        borderRadius: '8px',
        textAlign: 'center',
        backgroundColor: `${color}10`,
      }}
    >
      <div style={{ fontSize: '2rem', fontWeight: 'bold', color }}>{count}</div>
      <div style={{ fontSize: '0.9rem', color, fontWeight: 'bold', marginTop: '5px' }}>{label}</div>
    </div>
  );
}

// Status Badge Component
function StatusBadge({ status }: { status: string }) {
  const colors: Record<string, { bg: string; text: string }> = {
    proposed: { bg: '#e0e7ff', text: '#3730a3' },
    active: { bg: '#d1fae5', text: '#065f46' },
    paused: { bg: '#fef3c7', text: '#92400e' },
    under_review: { bg: '#dbeafe', text: '#1e40af' },
    closed: { bg: '#f3f4f6', text: '#374151' },
  };

  const color = colors[status] || colors.proposed;

  return (
    <span
      style={{
        padding: '2px 8px',
        borderRadius: '8px',
        fontSize: '0.75rem',
        fontWeight: 'bold',
        backgroundColor: color.bg,
        color: color.text,
        whiteSpace: 'nowrap',
      }}
    >
      {status.replace('_', ' ').toUpperCase()}
    </span>
  );
}

// Decision Badge Component
function DecisionBadge({ decision }: { decision: string }) {
  const colors: Record<string, string> = {
    stop: '#dc2626',
    continue: '#0066cc',
    standardize: '#059669',
    productize: '#7c3aed',
  };

  const color = colors[decision];

  return (
    <span
      style={{
        padding: '2px 8px',
        borderRadius: '8px',
        fontSize: '0.75rem',
        fontWeight: 'bold',
        backgroundColor: `${color}20`,
        color: color,
        whiteSpace: 'nowrap',
      }}
    >
      {decision.toUpperCase()}
    </span>
  );
}

// Flag Component
function Flag({ label, color }: { label: string; color: string }) {
  return (
    <span
      style={{
        padding: '2px 6px',
        borderRadius: '4px',
        fontSize: '0.7rem',
        fontWeight: 'bold',
        backgroundColor: `${color}20`,
        color: color,
        whiteSpace: 'nowrap',
      }}
    >
      {label}
    </span>
  );
}
