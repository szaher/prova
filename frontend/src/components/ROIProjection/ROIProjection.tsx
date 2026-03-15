import { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Card,
  Form,
  Table,
  InputNumber,
  Input,
  Button,
  Statistic,
  Divider,
  Select,
  Row,
  Col,
  Spin,
  Alert,
  message,
} from 'antd';
import { PlusOutlined, DeleteOutlined } from '@ant-design/icons';
import { businessApi } from '../../services/api';
import type { ROIProjection as ROIProjectionType } from '../../types';

interface ROIProjectionProps {
  experimentId: string;
  canEdit: boolean;
}

interface LineItem {
  key: string;
  label: string;
  amount: number;
}

function recordToLineItems(record: Record<string, number> | undefined): LineItem[] {
  if (!record) return [];
  return Object.entries(record).map(([label, amount]) => ({
    key: `${label}-${Math.random()}`,
    label,
    amount,
  }));
}

function lineItemsToRecord(items: LineItem[]): Record<string, number> {
  const record: Record<string, number> = {};
  items.forEach((item) => {
    if (item.label.trim()) {
      record[item.label.trim()] = item.amount;
    }
  });
  return record;
}

export function ROIProjection({ experimentId, canEdit }: ROIProjectionProps) {
  const queryClient = useQueryClient();
  const [messageApi, contextHolder] = message.useMessage();

  const [costs, setCosts] = useState<LineItem[]>([]);
  const [benefits, setBenefits] = useState<LineItem[]>([]);
  const [paybackPeriod, setPaybackPeriod] = useState<number | undefined>();
  const [discountRate, setDiscountRate] = useState<number | undefined>();
  const [npv, setNpv] = useState<number | undefined>();
  const [currency, setCurrency] = useState('USD');

  const { data, isLoading, isError } = useQuery({
    queryKey: ['roi-projection', experimentId],
    queryFn: () => businessApi.getROIProjection(experimentId),
  });

  useEffect(() => {
    if (data) {
      setCosts(recordToLineItems(data.costs));
      setBenefits(recordToLineItems(data.benefits));
      setPaybackPeriod(data.payback_period_months);
      setDiscountRate(data.discount_rate);
      setNpv(data.npv);
      setCurrency(data.currency || 'USD');
    }
  }, [data]);

  const upsertMutation = useMutation({
    mutationFn: (payload: Partial<ROIProjectionType>) =>
      businessApi.upsertROIProjection(experimentId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['roi-projection', experimentId] });
      messageApi.success('ROI projection saved successfully');
    },
    onError: () => {
      messageApi.error('Failed to save ROI projection');
    },
  });

  const handleSave = () => {
    upsertMutation.mutate({
      costs: lineItemsToRecord(costs),
      benefits: lineItemsToRecord(benefits),
      payback_period_months: paybackPeriod,
      discount_rate: discountRate,
      npv,
      currency,
    });
  };

  const addCost = () =>
    setCosts([...costs, { key: `cost-${Date.now()}`, label: '', amount: 0 }]);
  const addBenefit = () =>
    setBenefits([...benefits, { key: `benefit-${Date.now()}`, label: '', amount: 0 }]);

  const updateCost = (index: number, field: 'label' | 'amount', value: string | number) => {
    const updated = [...costs];
    updated[index] = { ...updated[index], [field]: value };
    setCosts(updated);
  };

  const updateBenefit = (index: number, field: 'label' | 'amount', value: string | number) => {
    const updated = [...benefits];
    updated[index] = { ...updated[index], [field]: value };
    setBenefits(updated);
  };

  const removeCost = (index: number) => setCosts(costs.filter((_, i) => i !== index));
  const removeBenefit = (index: number) => setBenefits(benefits.filter((_, i) => i !== index));

  const totalCosts = costs.reduce((sum, c) => sum + (c.amount || 0), 0);
  const totalBenefits = benefits.reduce((sum, b) => sum + (b.amount || 0), 0);
  const netValue = totalBenefits - totalCosts;

  if (isLoading) {
    return (
      <div style={{ padding: 40, textAlign: 'center' }}>
        <Spin tip="Loading ROI projection..." />
      </div>
    );
  }

  if (isError) {
    return <Alert type="error" message="Failed to load ROI projection data." showIcon />;
  }

  const costColumns = [
    {
      title: 'Cost Item',
      dataIndex: 'label',
      key: 'label',
      render: (text: string, _record: LineItem, index: number) =>
        canEdit ? (
          <Input
            value={text}
            onChange={(e) => updateCost(index, 'label', e.target.value)}
            placeholder="Cost item"
          />
        ) : (
          text
        ),
    },
    {
      title: `Amount (${currency})`,
      dataIndex: 'amount',
      key: 'amount',
      width: 180,
      render: (value: number, _record: LineItem, index: number) =>
        canEdit ? (
          <InputNumber
            value={value}
            onChange={(v) => updateCost(index, 'amount', v ?? 0)}
            style={{ width: '100%' }}
            formatter={(v) => `${v}`.replace(/\B(?=(\d{3})+(?!\d))/g, ',')}
            parser={(v) => Number(v?.replace(/,/g, '') ?? 0)}
            min={0}
          />
        ) : (
          value?.toLocaleString()
        ),
    },
    ...(canEdit
      ? [
          {
            title: '',
            key: 'action',
            width: 50,
            render: (_: unknown, _record: LineItem, index: number) => (
              <Button
                type="text"
                danger
                icon={<DeleteOutlined />}
                onClick={() => removeCost(index)}
                size="small"
              />
            ),
          },
        ]
      : []),
  ];

  const benefitColumns = [
    {
      title: 'Benefit Item',
      dataIndex: 'label',
      key: 'label',
      render: (text: string, _record: LineItem, index: number) =>
        canEdit ? (
          <Input
            value={text}
            onChange={(e) => updateBenefit(index, 'label', e.target.value)}
            placeholder="Benefit item"
          />
        ) : (
          text
        ),
    },
    {
      title: `Amount (${currency})`,
      dataIndex: 'amount',
      key: 'amount',
      width: 180,
      render: (value: number, _record: LineItem, index: number) =>
        canEdit ? (
          <InputNumber
            value={value}
            onChange={(v) => updateBenefit(index, 'amount', v ?? 0)}
            style={{ width: '100%' }}
            formatter={(v) => `${v}`.replace(/\B(?=(\d{3})+(?!\d))/g, ',')}
            parser={(v) => Number(v?.replace(/,/g, '') ?? 0)}
            min={0}
          />
        ) : (
          value?.toLocaleString()
        ),
    },
    ...(canEdit
      ? [
          {
            title: '',
            key: 'action',
            width: 50,
            render: (_: unknown, _record: LineItem, index: number) => (
              <Button
                type="text"
                danger
                icon={<DeleteOutlined />}
                onClick={() => removeBenefit(index)}
                size="small"
              />
            ),
          },
        ]
      : []),
  ];

  return (
    <>
      {contextHolder}
      {/* Currency Selector */}
      <Form layout="inline" style={{ marginBottom: 16 }}>
        <Form.Item label="Currency">
          <Select
            value={currency}
            onChange={setCurrency}
            disabled={!canEdit}
            style={{ width: 100 }}
            options={[
              { value: 'USD', label: 'USD' },
              { value: 'EUR', label: 'EUR' },
              { value: 'GBP', label: 'GBP' },
            ]}
          />
        </Form.Item>
      </Form>

      <Row gutter={16} style={{ marginBottom: 16 }}>
        {/* Costs Table */}
        <Col span={12}>
          <Card
            title="Costs"
            size="small"
            styles={{ header: { backgroundColor: '#fef2f2', color: '#991b1b' } }}
            extra={
              canEdit ? (
                <Button
                  type="dashed"
                  icon={<PlusOutlined />}
                  onClick={addCost}
                  size="small"
                >
                  Add Cost
                </Button>
              ) : undefined
            }
          >
            <Table
              dataSource={costs}
              columns={costColumns}
              pagination={false}
              size="small"
              rowKey="key"
              summary={() => (
                <Table.Summary.Row>
                  <Table.Summary.Cell index={0}>
                    <strong>Total</strong>
                  </Table.Summary.Cell>
                  <Table.Summary.Cell index={1}>
                    <strong style={{ color: '#991b1b' }}>
                      {totalCosts.toLocaleString()}
                    </strong>
                  </Table.Summary.Cell>
                  {canEdit && <Table.Summary.Cell index={2} />}
                </Table.Summary.Row>
              )}
            />
          </Card>
        </Col>

        {/* Benefits Table */}
        <Col span={12}>
          <Card
            title="Benefits"
            size="small"
            styles={{ header: { backgroundColor: '#f0fdf4', color: '#166534' } }}
            extra={
              canEdit ? (
                <Button
                  type="dashed"
                  icon={<PlusOutlined />}
                  onClick={addBenefit}
                  size="small"
                >
                  Add Benefit
                </Button>
              ) : undefined
            }
          >
            <Table
              dataSource={benefits}
              columns={benefitColumns}
              pagination={false}
              size="small"
              rowKey="key"
              summary={() => (
                <Table.Summary.Row>
                  <Table.Summary.Cell index={0}>
                    <strong>Total</strong>
                  </Table.Summary.Cell>
                  <Table.Summary.Cell index={1}>
                    <strong style={{ color: '#166534' }}>
                      {totalBenefits.toLocaleString()}
                    </strong>
                  </Table.Summary.Cell>
                  {canEdit && <Table.Summary.Cell index={2} />}
                </Table.Summary.Row>
              )}
            />
          </Card>
        </Col>
      </Row>

      <Divider />

      {/* Summary Statistics */}
      <Row gutter={24} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <Statistic
            title="Net Value"
            value={netValue}
            prefix={currency}
            precision={0}
            valueStyle={{ color: netValue >= 0 ? '#166534' : '#991b1b' }}
          />
        </Col>
        <Col span={6}>
          <div style={{ marginBottom: 8, color: 'rgba(0,0,0,0.45)', fontSize: 14 }}>
            Payback Period (months)
          </div>
          <InputNumber
            value={paybackPeriod}
            onChange={(v) => setPaybackPeriod(v ?? undefined)}
            disabled={!canEdit}
            min={0}
            style={{ width: '100%' }}
          />
        </Col>
        <Col span={6}>
          <div style={{ marginBottom: 8, color: 'rgba(0,0,0,0.45)', fontSize: 14 }}>
            Discount Rate (%)
          </div>
          <InputNumber
            value={discountRate}
            onChange={(v) => setDiscountRate(v ?? undefined)}
            disabled={!canEdit}
            min={0}
            max={100}
            step={0.1}
            style={{ width: '100%' }}
          />
        </Col>
        <Col span={6}>
          <div style={{ marginBottom: 8, color: 'rgba(0,0,0,0.45)', fontSize: 14 }}>
            NPV ({currency})
          </div>
          <InputNumber
            value={npv}
            onChange={(v) => setNpv(v ?? undefined)}
            disabled={!canEdit}
            formatter={(v) => `${v}`.replace(/\B(?=(\d{3})+(?!\d))/g, ',')}
            parser={(v) => Number(v?.replace(/,/g, '') ?? 0)}
            style={{ width: '100%' }}
          />
        </Col>
      </Row>

      {canEdit && (
        <Button
          type="primary"
          onClick={handleSave}
          loading={upsertMutation.isPending}
        >
          Save ROI Projection
        </Button>
      )}
    </>
  );
}
