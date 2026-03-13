import type { PortfolioKPIs } from '../../types';

interface DashboardKPIsProps {
  kpis: PortfolioKPIs;
}

interface KPICardProps {
  title: string;
  value: string | number;
  color?: string;
}

function KPICard({ title, value, color = '#3b82f6' }: KPICardProps) {
  return (
    <div
      style={{
        padding: '1.5rem',
        backgroundColor: 'white',
        border: '1px solid #e5e7eb',
        borderRadius: '0.5rem',
        boxShadow: '0 1px 3px 0 rgba(0, 0, 0, 0.1)',
      }}
    >
      <div
        style={{
          fontSize: '0.875rem',
          fontWeight: 500,
          color: '#6b7280',
          marginBottom: '0.5rem',
        }}
      >
        {title}
      </div>
      <div
        style={{
          fontSize: '2rem',
          fontWeight: 700,
          color: color,
        }}
      >
        {value}
      </div>
    </div>
  );
}

export function DashboardKPIs({ kpis }: DashboardKPIsProps) {
  const pendingDecisions = kpis.decision_breakdown?.pending ?? 0;

  return (
    <div style={{ width: '100%' }}>
      <div
        style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
          gap: '1rem',
          marginBottom: '1.5rem',
        }}
      >
        <KPICard title="Total Experiments" value={kpis.total_experiments} color="#374151" />
        <KPICard title="Active" value={kpis.active_experiments} color="#3b82f6" />
        <KPICard title="Incomplete" value={kpis.incomplete_experiments} color="#f97316" />
        <KPICard title="Stale" value={kpis.stale_experiments} color="#ef4444" />
        <KPICard title="Pending Decision" value={pendingDecisions} color="#eab308" />
        <KPICard
          title={`Total Spend (${kpis.spend_currency})`}
          value={`$${(kpis.total_recorded_spend ?? 0).toLocaleString()}`}
          color="#22c55e"
        />
      </div>
    </div>
  );
}
