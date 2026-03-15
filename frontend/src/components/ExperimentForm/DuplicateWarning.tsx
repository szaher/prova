import React from 'react';
import { Alert, Button, Space, Tag, Typography, List } from 'antd';
import { WarningOutlined } from '@ant-design/icons';

const { Text } = Typography;

interface DuplicateWarningProps {
  duplicates: Array<{
    id: string;
    title: string;
    similarity_score: number;
  }>;
  onConfirm: () => void;
  onCancel: () => void;
}

export const DuplicateWarning: React.FC<DuplicateWarningProps> = ({
  duplicates,
  onConfirm,
  onCancel,
}) => {
  if (!duplicates || duplicates.length === 0) {
    return null;
  }

  return (
    <Alert
      type="warning"
      showIcon
      icon={<WarningOutlined />}
      message="Potential Duplicate Experiments Found"
      description={
        <Space direction="vertical" style={{ width: '100%', marginTop: 8 }}>
          <Text>
            The following similar experiments already exist. Are you sure you want to
            create this experiment?
          </Text>

          <List
            size="small"
            dataSource={duplicates}
            renderItem={(duplicate) => (
              <List.Item
                extra={
                  <Tag color="orange">
                    {Math.round(duplicate.similarity_score * 100)}% similar
                  </Tag>
                }
              >
                <Text strong>{duplicate.title}</Text>
              </List.Item>
            )}
          />

          <Space style={{ marginTop: 8 }}>
            <Button onClick={onCancel}>Cancel</Button>
            <Button type="primary" danger onClick={onConfirm}>
              Create Anyway
            </Button>
          </Space>
        </Space>
      }
      style={{ marginTop: 16, marginBottom: 16 }}
    />
  );
};
