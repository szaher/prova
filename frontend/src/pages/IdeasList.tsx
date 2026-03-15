import { useState } from 'react';
import { Button, Card, Select, Radio, Space, Typography, Row, Col, Pagination, Spin, Empty } from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import { useQuery } from '@tanstack/react-query';
import { useSearchParams } from 'react-router-dom';
import { ideasApi } from '../services/api';
import { IdeaCard } from '../components/IdeaCard';
import { IdeaForm } from '../components/IdeaForm';
import type { IdeaListParams, PipelineStage, IdeaStatus } from '../types';

const { Title } = Typography;

export function IdeasListPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const [showIdeaForm, setShowIdeaForm] = useState(false);

  // Get filters from URL params
  const categoryId = searchParams.get('category_id') || undefined;
  const pipelineStage = searchParams.get('pipeline_stage') as PipelineStage | undefined;
  const status = searchParams.get('status') as IdeaStatus | undefined;
  const sort = searchParams.get('sort') || 'created_at';
  const order = searchParams.get('order') as 'asc' | 'desc' || 'desc';
  const page = parseInt(searchParams.get('page') || '1', 10);
  const perPage = parseInt(searchParams.get('per_page') || '20', 10);

  // Fetch categories
  const { data: categoriesData } = useQuery({
    queryKey: ['ideaCategories'],
    queryFn: () => ideasApi.listCategories(),
  });

  const categories = categoriesData?.categories || [];

  // Build query params
  const queryParams: IdeaListParams = {
    category_id: categoryId,
    pipeline_stage: pipelineStage,
    status,
    sort,
    order,
    page,
    per_page: perPage,
  };

  // Fetch ideas
  const { data, isLoading } = useQuery({
    queryKey: ['ideas', queryParams],
    queryFn: () => ideasApi.list(queryParams),
  });

  const updateFilter = (key: string, value: string | undefined) => {
    const newParams = new URLSearchParams(searchParams);
    if (value) {
      newParams.set(key, value);
    } else {
      newParams.delete(key);
    }
    // Reset to page 1 when filters change
    if (key !== 'page') {
      newParams.set('page', '1');
    }
    setSearchParams(newParams);
  };

  const handlePageChange = (newPage: number, newPerPage?: number) => {
    const newParams = new URLSearchParams(searchParams);
    newParams.set('page', String(newPage));
    if (newPerPage) {
      newParams.set('per_page', String(newPerPage));
    }
    setSearchParams(newParams);
  };

  const handleSortChange = (value: string) => {
    const sortMap: Record<string, { sort: string; order: 'asc' | 'desc' }> = {
      newest: { sort: 'created_at', order: 'desc' },
      most_voted: { sort: 'vote_count', order: 'desc' },
      recently_updated: { sort: 'updated_at', order: 'desc' },
    };
    const { sort: newSort, order: newOrder } = sortMap[value] || { sort: 'created_at', order: 'desc' };
    const newParams = new URLSearchParams(searchParams);
    newParams.set('sort', newSort);
    newParams.set('order', newOrder);
    newParams.set('page', '1');
    setSearchParams(newParams);
  };

  const getCurrentSortValue = () => {
    if (sort === 'created_at' && order === 'desc') return 'newest';
    if (sort === 'vote_count' && order === 'desc') return 'most_voted';
    if (sort === 'updated_at' && order === 'desc') return 'recently_updated';
    return 'newest';
  };

  const ideas = data?.ideas || [];
  const total = data?.total || 0;

  return (
    <div style={{ maxWidth: 1200, margin: '0 auto', padding: 20 }}>
      <Space direction="vertical" size="large" style={{ width: '100%' }}>
        <Row justify="space-between" align="middle">
          <Col>
            <Title level={2}>Ideas</Title>
          </Col>
          <Col>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setShowIdeaForm(true)}
              size="large"
            >
              Submit Idea
            </Button>
          </Col>
        </Row>

        <Card size="small">
          <Space direction="vertical" size="middle" style={{ width: '100%' }}>
            <Row gutter={16}>
              <Col xs={24} sm={8}>
                <Space direction="vertical" size="small" style={{ width: '100%' }}>
                  <label>Category</label>
                  <Select
                    allowClear
                    placeholder="All Categories"
                    value={categoryId}
                    onChange={(value) => updateFilter('category_id', value)}
                    style={{ width: '100%' }}
                    options={[
                      { value: undefined, label: 'All Categories' },
                      ...categories.map((cat) => ({
                        value: cat.id,
                        label: cat.name,
                      })),
                    ]}
                  />
                </Space>
              </Col>

              <Col xs={24} sm={8}>
                <Space direction="vertical" size="small" style={{ width: '100%' }}>
                  <label>Pipeline Stage</label>
                  <Select
                    allowClear
                    placeholder="All Stages"
                    value={pipelineStage}
                    onChange={(value) => updateFilter('pipeline_stage', value)}
                    style={{ width: '100%' }}
                    options={[
                      { value: undefined, label: 'All Stages' },
                      { value: 'p1_ideation', label: 'P1: Ideation' },
                      { value: 'p2_hypothesis', label: 'P2: Hypothesis' },
                      { value: 'p3_mvp', label: 'P3: MVP' },
                      { value: 'p4_productization', label: 'P4: Productization' },
                    ]}
                  />
                </Space>
              </Col>

              <Col xs={24} sm={8}>
                <Space direction="vertical" size="small" style={{ width: '100%' }}>
                  <label>Status</label>
                  <Select
                    allowClear
                    placeholder="All Statuses"
                    value={status}
                    onChange={(value) => updateFilter('status', value)}
                    style={{ width: '100%' }}
                    options={[
                      { value: undefined, label: 'All Statuses' },
                      { value: 'submitted', label: 'Submitted' },
                      { value: 'in_progress', label: 'In Progress' },
                      { value: 'archived', label: 'Archived' },
                    ]}
                  />
                </Space>
              </Col>
            </Row>

            <div>
              <Space direction="vertical" size="small">
                <label>Sort By</label>
                <Radio.Group
                  value={getCurrentSortValue()}
                  onChange={(e) => handleSortChange(e.target.value)}
                  optionType="button"
                  buttonStyle="solid"
                >
                  <Radio.Button value="newest">Newest</Radio.Button>
                  <Radio.Button value="most_voted">Most Voted</Radio.Button>
                  <Radio.Button value="recently_updated">Recently Updated</Radio.Button>
                </Radio.Group>
              </Space>
            </div>
          </Space>
        </Card>

        {isLoading ? (
          <div style={{ textAlign: 'center', padding: '60px 0' }}>
            <Spin size="large" />
          </div>
        ) : ideas.length === 0 ? (
          <Empty description="No ideas found" />
        ) : (
          <>
            <div>
              {ideas.map((idea) => (
                <IdeaCard key={idea.id} idea={idea} />
              ))}
            </div>

            <div style={{ display: 'flex', justifyContent: 'center', marginTop: 24 }}>
              <Pagination
                current={page}
                pageSize={perPage}
                total={total}
                onChange={handlePageChange}
                showSizeChanger
                showTotal={(total) => `Total ${total} ideas`}
                pageSizeOptions={['10', '20', '50', '100']}
              />
            </div>
          </>
        )}
      </Space>

      <IdeaForm
        visible={showIdeaForm}
        onClose={() => setShowIdeaForm(false)}
        onSuccess={() => setShowIdeaForm(false)}
      />
    </div>
  );
}
