import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Typography, Skeleton, Result, Row, Col } from 'antd';
import { portfolioApi, experimentsApi, ideasApi } from '../services/api';
import { DashboardKPIs } from '../components/DashboardKPIs';
import { DashboardCharts } from '../components/DashboardCharts';
import { PortfolioTable } from '../components/PortfolioTable';
import { PipelineSummary } from '../components/PipelineSummary';
import type { ExperimentStatus, ReviewState } from '../types';

const { Title, Text } = Typography;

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

  // Fetch pipeline summary for charts
  const { data: pipelineData } = useQuery({
    queryKey: ['pipelineSummary'],
    queryFn: () => ideasApi.getPipelineSummary(),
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
      <div style={{ padding: 32, maxWidth: 1400, margin: '0 auto' }}>
        <Skeleton active paragraph={{ rows: 1 }} style={{ marginBottom: 24 }} />
        <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <Col xs={24} sm={12} md={8} lg={4} key={i}>
              <Skeleton.Button active block style={{ height: 80 }} />
            </Col>
          ))}
        </Row>
        <Skeleton active paragraph={{ rows: 8 }} />
      </div>
    );
  }

  if (!summaryData || !experimentsData) {
    return (
      <Result
        status="error"
        title="Error loading data"
        subTitle="Failed to load portfolio data. Please try again."
      />
    );
  }

  return (
    <div style={{ padding: 32, maxWidth: 1400, margin: '0 auto' }}>
      <div style={{ marginBottom: 24 }}>
        <Title level={2} style={{ marginBottom: 4 }}>
          AI Experiment Portfolio
        </Title>
        <Text type="secondary">
          Last updated: {new Date(summaryData.generated_at).toLocaleString()}
        </Text>
      </div>

      <DashboardKPIs kpis={summaryData.kpis} />

      <div style={{ marginTop: 24, marginBottom: 24 }}>
        <DashboardCharts
          kpis={summaryData.kpis}
          pipelineStages={pipelineData?.stages}
        />
      </div>

      <div style={{ marginTop: 24, marginBottom: 24 }}>
        <PipelineSummary />
      </div>

      <div style={{ marginTop: 24 }}>
        <Title level={3} style={{ marginBottom: 16 }}>
          All Experiments
        </Title>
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
