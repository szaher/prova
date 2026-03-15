import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Typography,
  Card,
  Statistic,
  Table,
  Tag,
  Button,
  Space,
  Row,
  Col,
  Skeleton,
  Result,
  Input,
  Divider,
} from 'antd';
import { PrinterOutlined, ReloadOutlined } from '@ant-design/icons';
import { portfolioApi } from '../services/api';
import type { PortfolioSummary } from '../types';

const { Title, Text } = Typography;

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
      <div style={{ maxWidth: 1200, margin: '0 auto', padding: 20 }}>
        <Skeleton active paragraph={{ rows: 2 }} />
        <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <Col xs={24} sm={12} md={8} lg={4} key={i}>
              <Skeleton.Button active block style={{ height: 80 }} />
            </Col>
          ))}
        </Row>
        <Skeleton active paragraph={{ rows: 8 }} style={{ marginTop: 24 }} />
      </div>
    );
  }

  if (error) {
    return (
      <Result
        status="error"
        title="Failed to load review summary"
        extra={
          <Button type="primary" icon={<ReloadOutlined />} onClick={() => refetch()}>
            Retry
          </Button>
        }
      />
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

  const decisionColors: Record<string, string> = {
    stop: 'red',
    continue: 'blue',
    standardize: 'green',
    productize: 'purple',
  };

  const statusColors: Record<string, string> = {
    proposed: 'default',
    active: 'success',
    paused: 'warning',
    under_review: 'processing',
    closed: 'default',
  };

  const tableColumns = [
    {
      title: 'Title',
      dataIndex: 'title',
      key: 'title',
    },
    {
      title: 'Team',
      dataIndex: 'team',
      key: 'team',
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      align: 'center' as const,
      render: (status: string) => (
        <Tag color={statusColors[status] || 'default'}>
          {status.replace('_', ' ').toUpperCase()}
        </Tag>
      ),
    },
    {
      title: 'Score',
      dataIndex: 'composite_score',
      key: 'composite_score',
      align: 'center' as const,
      render: (score?: number | null) => score ? score.toFixed(2) : '-',
    },
    {
      title: 'Spend',
      dataIndex: 'total_spend',
      key: 'total_spend',
      align: 'right' as const,
      render: (spend: number) => (spend ?? 0).toLocaleString(),
    },
    {
      title: 'Decision',
      dataIndex: 'latest_decision',
      key: 'latest_decision',
      align: 'center' as const,
      render: (decision?: string | null) =>
        decision ? (
          <Tag color={decisionColors[decision] || 'default'}>
            {decision.toUpperCase()}
          </Tag>
        ) : (
          <Text type="secondary">None</Text>
        ),
    },
    {
      title: 'Flags',
      key: 'flags',
      align: 'center' as const,
      render: (_: unknown, record: any) => (
        <Space size={4} wrap>
          {record.is_stale && <Tag color="error">Stale</Tag>}
          {record.is_incomplete && <Tag color="warning">Incomplete</Tag>}
        </Space>
      ),
    },
  ];

  return (
    <div style={{ maxWidth: 1200, margin: '0 auto', padding: 20 }}>
      {/* Print controls - hidden during print */}
      <div className="no-print">
        <Space size="middle" align="end" style={{ marginBottom: 20 }}>
          <div>
            <Text style={{ display: 'block', marginBottom: 4, fontSize: '0.9rem' }}>Period Start</Text>
            <Input
              type="date"
              value={periodStart}
              onChange={(e) => setPeriodStart(e.target.value)}
              style={{ width: 160 }}
            />
          </div>
          <div>
            <Text style={{ display: 'block', marginBottom: 4, fontSize: '0.9rem' }}>Period End</Text>
            <Input
              type="date"
              value={periodEnd}
              onChange={(e) => setPeriodEnd(e.target.value)}
              style={{ width: 160 }}
            />
          </div>
          <Button type="primary" icon={<ReloadOutlined />} onClick={() => refetch()}>
            Update
          </Button>
          <Button icon={<PrinterOutlined />} onClick={handlePrint} style={{ backgroundColor: '#52c41a', color: 'white', borderColor: '#52c41a' }}>
            Print / Save PDF
          </Button>
        </Space>
      </div>

      {/* Main content - optimized for printing */}
      <div className="print-content">
        {/* Header */}
        <div style={{ marginBottom: 30, borderBottom: '2px solid #333', paddingBottom: 15 }}>
          <Title level={2} style={{ margin: '0 0 8px 0' }}>Experiment Portfolio Review</Title>
          <Text type="secondary">Generated: {new Date(data.generated_at).toLocaleString()}</Text>
          {(periodStart || periodEnd) && (
            <div>
              <Text type="secondary">Period: {periodStart || 'Start'} to {periodEnd || 'End'}</Text>
            </div>
          )}
        </div>

        {/* KPIs Section */}
        <Card title="Portfolio KPIs" size="small" style={{ marginBottom: 24 }}>
          <Row gutter={[16, 16]}>
            <Col xs={24} sm={12} md={8} lg={4}>
              <Statistic title="Total Experiments" value={kpis.total_experiments} />
            </Col>
            <Col xs={24} sm={12} md={8} lg={4}>
              <Statistic title="Active Experiments" value={kpis.active_experiments} valueStyle={{ color: '#52c41a' }} />
            </Col>
            <Col xs={24} sm={12} md={8} lg={4}>
              <Statistic title="Incomplete" value={kpis.incomplete_experiments} valueStyle={{ color: '#1677ff' }} />
            </Col>
            <Col xs={24} sm={12} md={8} lg={4}>
              <Statistic
                title="Total Spend"
                value={kpis.total_recorded_spend ?? 0}
                prefix={kpis.spend_currency}
                valueStyle={{ color: '#722ed1' }}
                formatter={(val) => ` ${Number(val).toLocaleString()}`}
              />
            </Col>
            <Col xs={24} sm={12} md={8} lg={4}>
              <Statistic title="Pending Decision" value={kpis.decision_breakdown?.pending ?? 0} valueStyle={{ color: '#faad14' }} />
            </Col>
            <Col xs={24} sm={12} md={8} lg={4}>
              <Statistic title="Stale Experiments" value={kpis.stale_experiments} valueStyle={{ color: '#ff4d4f' }} />
            </Col>
          </Row>
        </Card>

        {/* Decision Summary */}
        <Card title="Decision Summary" size="small" style={{ marginBottom: 24 }}>
          <Row gutter={[16, 16]}>
            {Object.entries(decisionsByType).map(([type, count]) => (
              <Col xs={12} sm={6} key={type}>
                <Card
                  size="small"
                  style={{ textAlign: 'center', borderColor: decisionColors[type] === 'red' ? '#ff4d4f' : decisionColors[type] === 'blue' ? '#1677ff' : decisionColors[type] === 'green' ? '#52c41a' : '#722ed1' }}
                >
                  <Statistic
                    title={type.charAt(0).toUpperCase() + type.slice(1)}
                    value={count}
                    valueStyle={{
                      color: decisionColors[type] === 'red' ? '#ff4d4f' : decisionColors[type] === 'blue' ? '#1677ff' : decisionColors[type] === 'green' ? '#52c41a' : '#722ed1',
                      fontWeight: 'bold',
                    }}
                  />
                </Card>
              </Col>
            ))}
          </Row>
        </Card>

        {/* Experiments Table */}
        <Card title="Experiment Summary" size="small" style={{ marginBottom: 24 }}>
          <Table
            columns={tableColumns}
            dataSource={experiments}
            rowKey="id"
            pagination={false}
            size="small"
            bordered
          />
        </Card>

        {/* Footer */}
        <Divider />
        <Space direction="vertical" size={0}>
          <Text type="secondary">AI Experiment Hub - Portfolio Review</Text>
          <Text type="secondary">Generated on {new Date().toLocaleDateString()}</Text>
        </Space>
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
          h1 { font-size: 1.5rem; }
          h2 { font-size: 1.2rem; page-break-after: avoid; }
          table { page-break-inside: auto; }
          tr { page-break-inside: avoid; page-break-after: auto; }
          thead { display: table-header-group; }
          section { page-break-inside: avoid; }
        }
        @page { margin: 1cm; }
      `}</style>
    </div>
  );
}
