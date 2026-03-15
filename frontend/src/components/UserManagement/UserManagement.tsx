import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Table, Select, Switch, Input, message } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { adminApi } from '../../services/api';
import type { User, UserRole } from '../../types';

const { Search } = Input;


export function UserManagement() {
  const [searchTerm, setSearchTerm] = useState('');
  const queryClient = useQueryClient();

  const { data, isLoading } = useQuery({
    queryKey: ['users'],
    queryFn: adminApi.listUsers,
  });

  const updateRoleMutation = useMutation({
    mutationFn: ({ subjectId, role }: { subjectId: string; role: UserRole }) =>
      adminApi.updateUserRole(subjectId, role),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] });
      message.success('User role updated successfully');
    },
    onError: (error: any) => {
      message.error(`Failed to update user role: ${error.message}`);
    },
  });

  const updateActiveMutation = useMutation({
    mutationFn: ({ subjectId, isActive }: { subjectId: string; isActive: boolean }) =>
      adminApi.updateUserActive(subjectId, isActive),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] });
      message.success('User status updated successfully');
    },
    onError: (error: any) => {
      message.error(`Failed to update user status: ${error.message}`);
    },
  });

  const users = data?.users || [];
  const filteredUsers = users.filter(
    (user) =>
      user.display_name.toLowerCase().includes(searchTerm.toLowerCase()) ||
      user.email.toLowerCase().includes(searchTerm.toLowerCase())
  );

  const columns: ColumnsType<User> = [
    {
      title: 'Display Name',
      dataIndex: 'display_name',
      key: 'display_name',
      sorter: (a, b) => a.display_name.localeCompare(b.display_name),
    },
    {
      title: 'Email',
      dataIndex: 'email',
      key: 'email',
      sorter: (a, b) => a.email.localeCompare(b.email),
    },
    {
      title: 'Role',
      dataIndex: 'role',
      key: 'role',
      render: (role: UserRole, record) => (
        <Select
          value={role}
          onChange={(newRole) =>
            updateRoleMutation.mutate({ subjectId: record.subject_id, role: newRole })
          }
          style={{ width: 120 }}
          options={[
            { value: 'admin', label: 'Admin' },
            { value: 'editor', label: 'Editor' },
            { value: 'viewer', label: 'Viewer' },
          ]}
        />
      ),
      filters: [
        { text: 'Admin', value: 'admin' },
        { text: 'Editor', value: 'editor' },
        { text: 'Viewer', value: 'viewer' },
      ],
      onFilter: (value, record) => record.role === value,
    },
    {
      title: 'Active',
      dataIndex: 'is_active',
      key: 'is_active',
      render: (isActive: boolean, record) => (
        <Switch
          checked={isActive}
          onChange={(checked) =>
            updateActiveMutation.mutate({ subjectId: record.subject_id, isActive: checked })
          }
        />
      ),
      filters: [
        { text: 'Active', value: true },
        { text: 'Inactive', value: false },
      ],
      onFilter: (value, record) => record.is_active === value,
    },
    {
      title: 'Last Login',
      dataIndex: 'last_login_at',
      key: 'last_login_at',
      render: (lastLogin?: string) =>
        lastLogin ? new Date(lastLogin).toLocaleString() : 'Never',
      sorter: (a, b) => {
        if (!a.last_login_at) return 1;
        if (!b.last_login_at) return -1;
        return new Date(a.last_login_at).getTime() - new Date(b.last_login_at).getTime();
      },
    },
  ];

  return (
    <div>
      <div style={{ marginBottom: 16 }}>
        <Search
          placeholder="Search by name or email"
          allowClear
          onChange={(e) => setSearchTerm(e.target.value)}
          style={{ width: 300 }}
        />
      </div>
      <Table
        columns={columns}
        dataSource={filteredUsers}
        rowKey="id"
        loading={isLoading}
        pagination={{
          pageSize: 20,
          showSizeChanger: true,
          showTotal: (total) => `Total ${total} users`,
        }}
      />
    </div>
  );
}
