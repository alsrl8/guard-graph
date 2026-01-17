import React, { useEffect, useState } from 'react';
import { Table, Button, Modal, Form, Input, Select, Typography, Space, message, Tabs } from 'antd';
import { PlusOutlined, DeleteOutlined } from '@ant-design/icons';
import api from '../services/api';

const { Title } = Typography;

const Policies: React.FC = () => {
  const [policies, setPolicies] = useState<string[][]>([]);
  const [roles, setRoles] = useState<string[][]>([]);
  const [loading, setLoading] = useState(true);
  const [policyModalVisible, setPolicyModalVisible] = useState(false);
  const [roleModalVisible, setRoleModalVisible] = useState(false);
  const [policyForm] = Form.useForm();
  const [roleForm] = Form.useForm();

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [policiesRes, rolesRes] = await Promise.all([
        api.getPolicies(),
        api.getRoles(),
      ]);
      setPolicies(policiesRes.data.policies || []);
      setRoles(rolesRes.data.roles || []);
    } catch (error) {
      message.error('Failed to load policies');
      console.error('Failed to load policies:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleAddPolicy = async (values: any) => {
    try {
      const policy = [values.subject, values.object, values.action];
      await api.addPolicy(policy);
      message.success('Policy added successfully');
      setPolicyModalVisible(false);
      policyForm.resetFields();
      loadData();
    } catch (error) {
      message.error('Failed to add policy');
      console.error('Failed to add policy:', error);
    }
  };

  const handleRemovePolicy = async (policy: string[]) => {
    Modal.confirm({
      title: 'Are you sure you want to remove this policy?',
      onOk: async () => {
        try {
          await api.removePolicy(policy);
          message.success('Policy removed successfully');
          loadData();
        } catch (error) {
          message.error('Failed to remove policy');
          console.error('Failed to remove policy:', error);
        }
      },
    });
  };

  const handleAddRole = async (values: any) => {
    try {
      await api.addRole(values.user, values.role);
      message.success('Role assigned successfully');
      setRoleModalVisible(false);
      roleForm.resetFields();
      loadData();
    } catch (error) {
      message.error('Failed to assign role');
      console.error('Failed to assign role:', error);
    }
  };

  const handleRemoveRole = async (user: string, role: string) => {
    Modal.confirm({
      title: 'Are you sure you want to remove this role assignment?',
      onOk: async () => {
        try {
          await api.removeRole(user, role);
          message.success('Role assignment removed successfully');
          loadData();
        } catch (error) {
          message.error('Failed to remove role assignment');
          console.error('Failed to remove role assignment:', error);
        }
      },
    });
  };

  const policyColumns = [
    {
      title: 'Subject (Role)',
      dataIndex: '0',
      key: 'subject',
    },
    {
      title: 'Object',
      dataIndex: '1',
      key: 'object',
    },
    {
      title: 'Action',
      dataIndex: '2',
      key: 'action',
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: string[]) => (
        <Button
          type="link"
          danger
          icon={<DeleteOutlined />}
          onClick={() => handleRemovePolicy(record)}
        >
          Remove
        </Button>
      ),
    },
  ];

  const roleColumns = [
    {
      title: 'User',
      dataIndex: '0',
      key: 'user',
    },
    {
      title: 'Role',
      dataIndex: '1',
      key: 'role',
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: string[]) => (
        <Button
          type="link"
          danger
          icon={<DeleteOutlined />}
          onClick={() => handleRemoveRole(record[0], record[1])}
        >
          Remove
        </Button>
      ),
    },
  ];

  return (
    <div>
      <Title level={2} style={{ color: 'white', marginBottom: 24 }}>
        Policies & Roles
      </Title>

      <Tabs
        defaultActiveKey="policies"
        items={[
          {
            key: 'policies',
            label: 'Policies',
            children: (
              <div>
                <div style={{ marginBottom: 16 }}>
                  <Button
                    type="primary"
                    icon={<PlusOutlined />}
                    onClick={() => setPolicyModalVisible(true)}
                  >
                    Add Policy
                  </Button>
                </div>
                <Table
                  columns={policyColumns}
                  dataSource={policies}
                  rowKey={(record) => record.join('-')}
                  loading={loading}
                  pagination={{ pageSize: 10 }}
                />
              </div>
            ),
          },
          {
            key: 'roles',
            label: 'Role Assignments',
            children: (
              <div>
                <div style={{ marginBottom: 16 }}>
                  <Button
                    type="primary"
                    icon={<PlusOutlined />}
                    onClick={() => setRoleModalVisible(true)}
                  >
                    Assign Role
                  </Button>
                </div>
                <Table
                  columns={roleColumns}
                  dataSource={roles}
                  rowKey={(record) => record.join('-')}
                  loading={loading}
                  pagination={{ pageSize: 10 }}
                />
              </div>
            ),
          },
        ]}
      />

      <Modal
        title="Add New Policy"
        open={policyModalVisible}
        onCancel={() => {
          setPolicyModalVisible(false);
          policyForm.resetFields();
        }}
        onOk={() => policyForm.submit()}
      >
        <Form form={policyForm} onFinish={handleAddPolicy} layout="vertical">
          <Form.Item
            name="subject"
            label="Subject (Role)"
            rules={[{ required: true, message: 'Please enter subject' }]}
          >
            <Select>
              <Select.Option value="admin">admin</Select.Option>
              <Select.Option value="manager">manager</Select.Option>
              <Select.Option value="editor">editor</Select.Option>
              <Select.Option value="viewer">viewer</Select.Option>
            </Select>
          </Form.Item>
          
          <Form.Item
            name="object"
            label="Object"
            rules={[{ required: true, message: 'Please enter object' }]}
          >
            <Input placeholder="e.g., document" />
          </Form.Item>
          
          <Form.Item
            name="action"
            label="Action"
            rules={[{ required: true, message: 'Please select action' }]}
          >
            <Select>
              <Select.Option value="read">read</Select.Option>
              <Select.Option value="write">write</Select.Option>
              <Select.Option value="delete">delete</Select.Option>
              <Select.Option value="share">share</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="Assign Role"
        open={roleModalVisible}
        onCancel={() => {
          setRoleModalVisible(false);
          roleForm.resetFields();
        }}
        onOk={() => roleForm.submit()}
      >
        <Form form={roleForm} onFinish={handleAddRole} layout="vertical">
          <Form.Item
            name="user"
            label="User ID"
            rules={[{ required: true, message: 'Please enter user ID' }]}
          >
            <Input placeholder="e.g., alice" />
          </Form.Item>
          
          <Form.Item
            name="role"
            label="Role"
            rules={[{ required: true, message: 'Please select role' }]}
          >
            <Select>
              <Select.Option value="admin">admin</Select.Option>
              <Select.Option value="manager">manager</Select.Option>
              <Select.Option value="editor">editor</Select.Option>
              <Select.Option value="viewer">viewer</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default Policies;
