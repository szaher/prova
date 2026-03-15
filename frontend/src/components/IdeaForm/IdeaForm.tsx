import React, { useState, useEffect } from 'react';
import { Modal, Form, Input, Select, Alert, Space, Typography } from 'antd';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ideasApi } from '../../services/api';
import type { CreateIdeaRequest, UpdateIdeaRequest, Idea, SimilarIdea } from '../../types';

const { TextArea } = Input;
const { Text } = Typography;

interface IdeaFormProps {
  visible: boolean;
  onClose: () => void;
  onSuccess?: () => void;
  initialValues?: Partial<Idea>;
  ideaId?: string;
}

export const IdeaForm: React.FC<IdeaFormProps> = ({
  visible,
  onClose,
  onSuccess,
  initialValues,
  ideaId,
}) => {
  const queryClient = useQueryClient();
  const isEditMode = !!ideaId;

  const [formData, setFormData] = useState<CreateIdeaRequest>({
    title: initialValues?.title || '',
    problem_description: initialValues?.problem_description || '',
    proposed_approach: initialValues?.proposed_approach || '',
    expected_impact: initialValues?.expected_impact || '',
    category_id: initialValues?.category_id || '',
  });

  const [similarIdeas, setSimilarIdeas] = useState<SimilarIdea[]>([]);
  const [checkedDuplicates, setCheckedDuplicates] = useState(false);

  // Fetch categories
  const { data: categoriesData } = useQuery({
    queryKey: ['ideaCategories'],
    queryFn: () => ideasApi.listCategories(),
  });

  const categories = categoriesData?.categories || [];

  // Reset form when modal opens/closes
  useEffect(() => {
    if (visible) {
      setFormData({
        title: initialValues?.title || '',
        problem_description: initialValues?.problem_description || '',
        proposed_approach: initialValues?.proposed_approach || '',
        expected_impact: initialValues?.expected_impact || '',
        category_id: initialValues?.category_id || '',
      });
      setSimilarIdeas([]);
      setCheckedDuplicates(false);
    }
  }, [visible, initialValues]);

  // Check duplicates mutation
  const checkDuplicatesMutation = useMutation({
    mutationFn: () => ideasApi.checkDuplicates({
      title: formData.title,
      problem_description: formData.problem_description,
    }),
    onSuccess: (data) => {
      setSimilarIdeas(data.similar_ideas || []);
      setCheckedDuplicates(true);
    },
  });

  // Create mutation
  const createMutation = useMutation({
    mutationFn: (data: CreateIdeaRequest) => ideasApi.create(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
      queryClient.invalidateQueries({ queryKey: ['pipelineSummary'] });
      onSuccess?.();
      onClose();
    },
  });

  // Update mutation
  const updateMutation = useMutation({
    mutationFn: (data: UpdateIdeaRequest) => ideasApi.update(ideaId!, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ideas'] });
      queryClient.invalidateQueries({ queryKey: ['idea', ideaId] });
      onSuccess?.();
      onClose();
    },
  });

  const handleTitleBlur = () => {
    if (formData.title.trim() && formData.problem_description.trim() && !isEditMode) {
      checkDuplicatesMutation.mutate();
    }
  };

  const handleProblemDescriptionBlur = () => {
    if (formData.title.trim() && formData.problem_description.trim() && !isEditMode) {
      checkDuplicatesMutation.mutate();
    }
  };

  const handleSubmit = () => {
    if (!formData.title.trim() || !formData.problem_description.trim() || !formData.category_id) {
      return;
    }

    if (isEditMode) {
      const updateData: UpdateIdeaRequest = {
        title: formData.title,
        problem_description: formData.problem_description,
        proposed_approach: formData.proposed_approach || undefined,
        expected_impact: formData.expected_impact || undefined,
        category_id: formData.category_id,
      };
      updateMutation.mutate(updateData);
    } else {
      createMutation.mutate(formData);
    }
  };

  const isLoading = createMutation.isPending || updateMutation.isPending;

  return (
    <Modal
      title={isEditMode ? 'Edit Idea' : 'Submit Idea'}
      open={visible}
      onCancel={onClose}
      onOk={handleSubmit}
      okText={isEditMode ? 'Save Changes' : 'Submit Idea'}
      confirmLoading={isLoading}
      width={600}
      okButtonProps={{ disabled: !formData.title.trim() || !formData.problem_description.trim() || !formData.category_id }}
    >
      <Form layout="vertical">
        <Form.Item label="Title" required>
          <Input
            value={formData.title}
            onChange={(e) => setFormData({ ...formData, title: e.target.value })}
            onBlur={handleTitleBlur}
            maxLength={255}
            showCount
            disabled={isLoading}
            placeholder="Brief title for your idea"
          />
        </Form.Item>

        <Form.Item label="Problem Description" required>
          <TextArea
            value={formData.problem_description}
            onChange={(e) => setFormData({ ...formData, problem_description: e.target.value })}
            onBlur={handleProblemDescriptionBlur}
            rows={4}
            disabled={isLoading}
            placeholder="Describe the problem this idea addresses"
          />
        </Form.Item>

        {!isEditMode && checkedDuplicates && similarIdeas.length > 0 && (
          <Alert
            type="warning"
            showIcon
            message="Similar Ideas Found"
            description={
              <Space direction="vertical" size="small" style={{ width: '100%' }}>
                <Text>The following similar ideas already exist:</Text>
                {similarIdeas.map((idea) => (
                  <div key={idea.id}>
                    <Text strong>{idea.title}</Text>
                    <Text type="secondary" style={{ marginLeft: 8, fontSize: '0.85rem' }}>
                      (Similarity: {(idea.similarity_score * 100).toFixed(0)}%)
                    </Text>
                  </div>
                ))}
              </Space>
            }
            style={{ marginBottom: 16 }}
          />
        )}

        <Form.Item label="Proposed Approach">
          <TextArea
            value={formData.proposed_approach || ''}
            onChange={(e) => setFormData({ ...formData, proposed_approach: e.target.value })}
            rows={3}
            disabled={isLoading}
            placeholder="How would you approach solving this problem? (optional)"
          />
        </Form.Item>

        <Form.Item label="Expected Impact">
          <TextArea
            value={formData.expected_impact || ''}
            onChange={(e) => setFormData({ ...formData, expected_impact: e.target.value })}
            rows={3}
            disabled={isLoading}
            placeholder="What impact do you expect from this idea? (optional)"
          />
        </Form.Item>

        <Form.Item label="Category" required>
          <Select
            value={formData.category_id || undefined}
            onChange={(value) => setFormData({ ...formData, category_id: value })}
            disabled={isLoading}
            placeholder="Select a category"
            options={categories.map((cat) => ({
              value: cat.id,
              label: cat.name,
            }))}
          />
        </Form.Item>
      </Form>
    </Modal>
  );
};
