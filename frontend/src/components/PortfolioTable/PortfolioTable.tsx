import { Table, Tag, Tooltip, Input, Select, Row, Col, Space, Progress } from 'antd';
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table';
import type { SorterResult } from 'antd/es/table/interface';
import type { ExperimentListItem, ExperimentStatus, ReviewState } from '../../types';

interface PortfolioTableProps {
  experiments: ExperimentListItem[];
  filters: {
    team?: string;
    status?: ExperimentStatus;
    review_state?: ReviewState;
  };
  onFilterChange: (filters: {
    team?: string;
    status?: ExperimentStatus;
    review_state?: ReviewState;
  }) => void;
  onSort: (field: string) => void;
  currentSort?: string;
  currentOrder?: 'asc' | 'desc';
  total: number;
  page: number;
  perPage: number;
  onPageChange: (page: number) => void;
}

const STATUS_COLORS: Record<ExperimentStatus, string> = {
  proposed: 'default',
  active: 'blue',
  paused: 'warning',
  under_review: 'orange',
  closed: 'success',
};

const STATUS_LABELS: Record<ExperimentStatus, string> = {
  proposed: 'Proposed',
  active: 'Active',
  paused: 'Paused',
  under_review: 'Under Review',
  closed: 'Closed',
};

export function PortfolioTable({
  experiments,
  filters,
  onFilterChange,
  onSort,
  currentSort,
  currentOrder,
  total,
  page,
  perPage,
  onPageChange,
}: PortfolioTableProps) {

  const columns: ColumnsType<ExperimentListItem> = [
    {
      title: 'Title',
      dataIndex: 'title',
      key: 'title',
      sorter: true,
      sortOrder: currentSort === 'title' ? (currentOrder === 'asc' ? 'ascend' : 'descend') : undefined,
      render: (title: string, record: ExperimentListItem) => (
        <Space>
          <span style={{ color: '#1677ff', fontWeight: 500 }}>{title}</span>
          {record.is_stale && (
            <Tooltip title="This experiment has not been updated recently">
              <Tag color="error">STALE</Tag>
            </Tooltip>
          )}
        </Space>
      ),
    },
    {
      title: 'Owner',
      dataIndex: 'owner_name',
      key: 'owner_name',
      sorter: true,
      sortOrder: currentSort === 'owner_name' ? (currentOrder === 'asc' ? 'ascend' : 'descend') : undefined,
    },
    {
      title: 'Team',
      dataIndex: 'team',
      key: 'team',
      sorter: true,
      sortOrder: currentSort === 'team' ? (currentOrder === 'asc' ? 'ascend' : 'descend') : undefined,
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      sorter: true,
      sortOrder: currentSort === 'status' ? (currentOrder === 'asc' ? 'ascend' : 'descend') : undefined,
      render: (status: ExperimentStatus) => (
        <Tag color={STATUS_COLORS[status]}>{STATUS_LABELS[status]}</Tag>
      ),
    },
    {
      title: 'Score',
      dataIndex: 'composite_score',
      key: 'composite_score',
      sorter: true,
      sortOrder: currentSort === 'composite_score' ? (currentOrder === 'asc' ? 'ascend' : 'descend') : undefined,
      render: (score?: number | null) =>
        score !== undefined && score !== null ? score.toFixed(2) : '\u2014',
    },
    {
      title: 'Spend',
      dataIndex: 'total_spend',
      key: 'total_spend',
      sorter: true,
      sortOrder: currentSort === 'total_spend' ? (currentOrder === 'asc' ? 'ascend' : 'descend') : undefined,
      render: (spend?: number) => `$${(spend ?? 0).toLocaleString()}`,
    },
    {
      title: 'MVP',
      key: 'mvp',
      width: 80,
      render: (_: unknown, _record: ExperimentListItem) => {
        // MVP completion is not on the list item type, so show a placeholder indicator
        // In a real implementation, the backend would include mvp_completion on ExperimentListItem
        return (
          <Tooltip title="MVP completion">
            <Progress
              type="circle"
              size={28}
              percent={0}
              strokeColor="#3b82f6"
              format={() => ''}
            />
          </Tooltip>
        );
      },
    },
    {
      title: 'Decision',
      dataIndex: 'latest_decision',
      key: 'latest_decision',
      render: (decision?: string) =>
        decision ? (
          <span style={{ textTransform: 'capitalize' }}>{decision.replace('_', ' ')}</span>
        ) : (
          '\u2014'
        ),
    },
  ];

  const handleTableChange = (
    pagination: TablePaginationConfig,
    _filters: Record<string, any>,
    sorter: SorterResult<ExperimentListItem> | SorterResult<ExperimentListItem>[],
  ) => {
    if (pagination.current) {
      onPageChange(pagination.current);
    }
    if (!Array.isArray(sorter) && sorter.field) {
      onSort(sorter.field as string);
    }
  };

  return (
    <div style={{ width: '100%' }}>
      {/* Filters */}
      <Row gutter={16} style={{ marginBottom: 16 }}>
        <Col xs={24} sm={8}>
          <label style={{ display: 'block', fontSize: 14, fontWeight: 500, marginBottom: 4 }}>
            Team
          </label>
          <Input
            placeholder="Filter by team..."
            value={filters.team || ''}
            onChange={(e) => onFilterChange({ ...filters, team: e.target.value || undefined })}
            allowClear
          />
        </Col>
        <Col xs={24} sm={8}>
          <label style={{ display: 'block', fontSize: 14, fontWeight: 500, marginBottom: 4 }}>
            Status
          </label>
          <Select
            placeholder="All statuses"
            value={filters.status || undefined}
            onChange={(value) => onFilterChange({ ...filters, status: value || undefined })}
            allowClear
            style={{ width: '100%' }}
            options={[
              { value: 'proposed', label: 'Proposed' },
              { value: 'active', label: 'Active' },
              { value: 'paused', label: 'Paused' },
              { value: 'under_review', label: 'Under Review' },
              { value: 'closed', label: 'Closed' },
            ]}
          />
        </Col>
        <Col xs={24} sm={8}>
          <label style={{ display: 'block', fontSize: 14, fontWeight: 500, marginBottom: 4 }}>
            Review State
          </label>
          <Select
            placeholder="All review states"
            value={filters.review_state || undefined}
            onChange={(value) => onFilterChange({ ...filters, review_state: value || undefined })}
            allowClear
            style={{ width: '100%' }}
            options={[
              { value: 'draft', label: 'Draft' },
              { value: 'ready_for_review', label: 'Ready for Review' },
              { value: 'reviewed', label: 'Reviewed' },
            ]}
          />
        </Col>
      </Row>

      {/* Table */}
      <Table
        columns={columns}
        dataSource={experiments}
        rowKey="id"
        onChange={handleTableChange}
        pagination={{
          current: page,
          pageSize: perPage,
          total,
          showSizeChanger: false,
          showTotal: (total, range) => `Showing ${range[0]} to ${range[1]} of ${total} experiments`,
        }}
        rowClassName={(record) => (record.is_incomplete ? 'ant-table-row-incomplete' : '')}
        onRow={(record) => ({
          onClick: () => {
            window.location.href = `/experiments/${record.id}`;
          },
          style: {
            cursor: 'pointer',
            backgroundColor: record.is_incomplete ? '#fef3c7' : undefined,
          },
        })}
        locale={{ emptyText: 'No experiments found' }}
      />
    </div>
  );
}
