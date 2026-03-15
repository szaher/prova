import { useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  Card,
  Form,
  InputNumber,
  Input,
  Select,
  Button,
  Statistic,
  Row,
  Col,
  Spin,
  Alert,
  message,
} from 'antd';
import { businessApi } from '../../services/api';
import type { MarketAnalysis as MarketAnalysisType } from '../../types';

interface MarketAnalysisProps {
  experimentId: string;
  canEdit: boolean;
}

const CONFIDENCE_OPTIONS = [
  { value: 'low', label: 'Low' },
  { value: 'medium', label: 'Medium' },
  { value: 'high', label: 'High' },
];

const CURRENCY_OPTIONS = [
  { value: 'USD', label: 'USD' },
  { value: 'EUR', label: 'EUR' },
  { value: 'GBP', label: 'GBP' },
  { value: 'JPY', label: 'JPY' },
];

interface FormValues {
  currency: string;
  tam_value?: number;
  tam_source?: string;
  tam_confidence?: string;
  sam_value?: number;
  sam_source?: string;
  sam_confidence?: string;
  som_value?: number;
  som_source?: string;
  som_confidence?: string;
}

export function MarketAnalysis({ experimentId, canEdit }: MarketAnalysisProps) {
  const queryClient = useQueryClient();
  const [form] = Form.useForm<FormValues>();
  const [messageApi, contextHolder] = message.useMessage();

  const { data, isLoading, isError } = useQuery({
    queryKey: ['market-analysis', experimentId],
    queryFn: () => businessApi.getMarketAnalysis(experimentId),
  });

  useEffect(() => {
    if (data) {
      form.setFieldsValue({
        currency: data.currency || 'USD',
        tam_value: data.tam_value,
        tam_source: data.tam_source || undefined,
        tam_confidence: data.tam_confidence || 'medium',
        sam_value: data.sam_value,
        sam_source: data.sam_source || undefined,
        sam_confidence: data.sam_confidence || 'medium',
        som_value: data.som_value,
        som_source: data.som_source || undefined,
        som_confidence: data.som_confidence || 'medium',
      });
    }
  }, [data, form]);

  const upsertMutation = useMutation({
    mutationFn: (payload: Partial<MarketAnalysisType>) =>
      businessApi.upsertMarketAnalysis(experimentId, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['market-analysis', experimentId] });
      messageApi.success('Market analysis saved successfully');
    },
    onError: () => {
      messageApi.error('Failed to save market analysis');
    },
  });

  const handleSave = () => {
    const values = form.getFieldsValue();
    upsertMutation.mutate({
      currency: values.currency,
      tam_value: values.tam_value,
      tam_source: values.tam_source || undefined,
      tam_confidence: values.tam_confidence,
      sam_value: values.sam_value,
      sam_source: values.sam_source || undefined,
      sam_confidence: values.sam_confidence,
      som_value: values.som_value,
      som_source: values.som_source || undefined,
      som_confidence: values.som_confidence,
    });
  };

  if (isLoading) {
    return (
      <div style={{ padding: 40, textAlign: 'center' }}>
        <Spin tip="Loading market analysis..." />
      </div>
    );
  }

  if (isError) {
    return <Alert type="error" message="Failed to load market analysis data." showIcon />;
  }

  const currency = Form.useWatch('currency', form) || 'USD';

  const marketSegments: Array<{
    title: string;
    prefix: 'tam' | 'sam' | 'som';
    description: string;
  }> = [
    { title: 'TAM (Total Addressable Market)', prefix: 'tam', description: 'Total market demand for a product or service' },
    { title: 'SAM (Serviceable Addressable Market)', prefix: 'sam', description: 'Segment of TAM targeted by your products/services' },
    { title: 'SOM (Serviceable Obtainable Market)', prefix: 'som', description: 'Portion of SAM you can realistically capture' },
  ];

  return (
    <>
      {contextHolder}
      <Form
        form={form}
        layout="vertical"
        disabled={!canEdit}
        initialValues={{ currency: 'USD', tam_confidence: 'medium', sam_confidence: 'medium', som_confidence: 'medium' }}
      >
        {/* Summary Statistics */}
        {data && (
          <Row gutter={16} style={{ marginBottom: 24 }}>
            {data.tam_value != null && (
              <Col span={8}>
                <Statistic title="TAM" value={data.tam_value} prefix={currency} precision={0} />
              </Col>
            )}
            {data.sam_value != null && (
              <Col span={8}>
                <Statistic title="SAM" value={data.sam_value} prefix={currency} precision={0} />
              </Col>
            )}
            {data.som_value != null && (
              <Col span={8}>
                <Statistic title="SOM" value={data.som_value} prefix={currency} precision={0} />
              </Col>
            )}
          </Row>
        )}

        {/* Currency Selector */}
        <Form.Item label="Currency" name="currency" style={{ maxWidth: 200 }}>
          <Select options={CURRENCY_OPTIONS} />
        </Form.Item>

        {/* Market Segments */}
        {marketSegments.map((segment) => (
          <Card
            key={segment.prefix}
            title={segment.title}
            size="small"
            style={{ marginBottom: 16 }}
          >
            <Row gutter={16}>
              <Col span={8}>
                <Form.Item
                  label={`Value (${currency})`}
                  name={`${segment.prefix}_value`}
                >
                  <InputNumber
                    style={{ width: '100%' }}
                    placeholder="0"
                    formatter={(value) =>
                      `${value}`.replace(/\B(?=(\d{3})+(?!\d))/g, ',')
                    }
                    parser={(value: string | undefined) =>
                      Number(value?.replace(/,/g, '') ?? 0) as unknown as 0
                    }
                    min={0}
                  />
                </Form.Item>
              </Col>
              <Col span={8}>
                <Form.Item
                  label="Source"
                  name={`${segment.prefix}_source`}
                >
                  <Input placeholder="e.g., Gartner 2025" />
                </Form.Item>
              </Col>
              <Col span={8}>
                <Form.Item
                  label="Confidence"
                  name={`${segment.prefix}_confidence`}
                >
                  <Select options={CONFIDENCE_OPTIONS} />
                </Form.Item>
              </Col>
            </Row>
          </Card>
        ))}

        {canEdit && (
          <Form.Item>
            <Button
              type="primary"
              onClick={handleSave}
              loading={upsertMutation.isPending}
            >
              Save Market Analysis
            </Button>
          </Form.Item>
        )}
      </Form>
    </>
  );
}
