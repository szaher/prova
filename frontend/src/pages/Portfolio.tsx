import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { portfolioApi, experimentsApi } from '../services/api';
import { DashboardKPIs } from '../components/DashboardKPIs';
import { PortfolioTable } from '../components/PortfolioTable';
import type { ExperimentStatus, ReviewState } from '../types';

export function Portfolio() {
  // Read initial state from URL
  const searchParams = new URLSearchParams(window.location.search);
  const [filters, setFilters] = useState<{
    team?: string;
    status?: ExperimentStatus;
    review_state?: ReviewState;
  }>({
    team: searchParams.get('team') || undefined,
    status: (searchParams.get('status') as ExperimentStatus) || undefined,
    review_state: (searchParams.get('review_state') as ReviewState) || undefined,
  });
  const [sort, setSort] = useState<string | undefined>(searchParams.get('sort') || undefined);
  const [order, setOrder] = useState<'asc' | 'desc'>((searchParams.get('order') as 'asc' | 'desc') || 'desc');
  const [page, setPage] = useState<number>(parseInt(searchParams.get('page') || '1', 10));
  const [perPage] = useState<number>(20);

  // Sync filters, sort, order, and page to URL
  useEffect(() => {
    const params = new URLSearchParams();
    if (filters.team) params.set('team', filters.team);
    if (filters.status) params.set('status', filters.status);
    if (filters.review_state) params.set('review_state', filters.review_state);
    if (sort) params.set('sort', sort);
    if (order) params.set('order', order);
    if (page > 1) params.set('page', page.toString());

    const newUrl = `${window.location.pathname}${params.toString() ? `?${params.toString()}` : ''}`;
    window.history.replaceState({}, '', newUrl);
  }, [filters, sort, order, page]);

  // Fetch portfolio summary
  const {
    data: summaryData,
    isLoading: isSummaryLoading,
  } = useQuery({
    queryKey: ['portfolio-summary'],
    queryFn: () => portfolioApi.summary(),
    refetchInterval: 30000, // Auto-refresh every 30 seconds
  });

  // Fetch experiments list
  const {
    data: experimentsData,
    isLoading: isExperimentsLoading,
  } = useQuery({
    queryKey: ['experiments-list', filters, sort, order, page, perPage],
    queryFn: () =>
      experimentsApi.list({
        ...filters,
        sort,
        order,
        page,
        per_page: perPage,
      }),
    refetchInterval: 30000, // Auto-refresh every 30 seconds
  });

  const handleFilterChange = (newFilters: {
    team?: string;
    status?: ExperimentStatus;
    review_state?: ReviewState;
  }) => {
    setFilters(newFilters);
    setPage(1); // Reset to first page when filters change
  };

  const handleSort = (field: string) => {
    if (sort === field) {
      // Toggle order if same field
      setOrder(order === 'asc' ? 'desc' : 'asc');
    } else {
      // New field, default to desc
      setSort(field);
      setOrder('desc');
    }
    setPage(1); // Reset to first page when sort changes
  };

  const handlePageChange = (newPage: number) => {
    setPage(newPage);
  };

  const isLoading = isSummaryLoading || isExperimentsLoading;

  if (isLoading) {
    return (
      <div
        style={{
          display: 'flex',
          justifyContent: 'center',
          alignItems: 'center',
          minHeight: '100vh',
          fontSize: '1.25rem',
          color: '#666',
        }}
      >
        Loading...
      </div>
    );
  }

  if (!summaryData || !experimentsData) {
    return (
      <div
        style={{
          display: 'flex',
          justifyContent: 'center',
          alignItems: 'center',
          minHeight: '100vh',
          fontSize: '1.25rem',
          color: '#666',
        }}
      >
        Error loading data
      </div>
    );
  }

  return (
    <div style={{ padding: '2rem', maxWidth: '1400px', margin: '0 auto' }}>
      <div style={{ marginBottom: '2rem' }}>
        <h1 style={{ fontSize: '2rem', fontWeight: 700, color: '#111827', marginBottom: '0.5rem' }}>
          AI Experiment Portfolio
        </h1>
        <p style={{ fontSize: '0.875rem', color: '#6b7280' }}>
          Last updated: {new Date(summaryData.generated_at).toLocaleString()}
        </p>
      </div>

      <DashboardKPIs kpis={summaryData.kpis} />

      <div style={{ marginTop: '2rem' }}>
        <h2 style={{ fontSize: '1.5rem', fontWeight: 600, color: '#111827', marginBottom: '1rem' }}>
          All Experiments
        </h2>
        <PortfolioTable
          experiments={experimentsData.experiments}
          filters={filters}
          onFilterChange={handleFilterChange}
          onSort={handleSort}
          currentSort={sort}
          currentOrder={order}
          total={experimentsData.total}
          page={page}
          perPage={perPage}
          onPageChange={handlePageChange}
        />
      </div>
    </div>
  );
}
