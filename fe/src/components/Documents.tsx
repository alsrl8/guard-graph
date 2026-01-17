import React, { useEffect, useState } from 'react';
import { Table, Button, Modal, Form, Input, Select, Typography, Space, message, Tag } from 'antd';
import { PlusOutlined, EyeOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import api, { Document, User, Organization } from '../services/api';

const { Title } = Typography;
const { TextArea } = Input;

const Documents: React.FC = () => {
  const [documents, setDocuments] = useState<Document[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [organizations, setOrganizations] = useState<Organization[]>([]);
  const [loading, setLoading] = useState(true);
  const [modalVisible, setModalVisible] = useState(false);
  const [viewModalVisible, setViewModalVisible] = useState(false);
  const [selectedDoc, setSelectedDoc] = useState<Document | null>(null);
  const [currentUserId, setCurrentUserId] = useState<string>('alice'); // Default user for demo
  const [form] = Form.useForm();

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [docsRes, usersRes, orgsRes] = await Promise.all([
        api.getDocuments(),
        api.getUsers(),
        api.getOrganizations(),
      ]);
      setDocuments(docsRes.data);
      setUsers(usersRes.data);
      setOrganizations(orgsRes.data);
    } catch (error) {
      message.error('Failed to load documents');
      console.error('Failed to load documents:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleCreate = async (values: any) => {
    try {
      await api.createDocument(values, currentUserId);
      message.success('Document created successfully');
      setModalVisible(false);
      form.resetFields();
      loadData();
    } catch (error: any) {
      if (error.response?.status === 403) {
        message.error('Permission denied: You cannot create documents');
      } else {
        message.error('Failed to create document');
      }
      console.error('Failed to create document:', error);
    }
  };

  const handleView = async (doc: Document) => {
    try {
      const response = await api.getDocument(doc.id, currentUserId);
      setSelectedDoc(response.data);
      setViewModalVisible(true);
    } catch (error: any) {
      if (error.response?.status === 403) {
        message.error('Permission denied: You cannot view this document');
      } else {
        message.error('Failed to view document');
      }
      console.error('Failed to view document:', error);
    }
  };

  const handleDelete = async (docId: string) => {
    Modal.confirm({
      title: 'Are you sure you want to delete this document?',
      onOk: async () => {
        try {
          await api.deleteDocument(docId, currentUserId);
          message.success('Document deleted successfully');
          loadData();
        } catch (error: any) {
          if (error.response?.status === 403) {
            message.error('Permission denied: You cannot delete this document');
          } else {
            message.error('Failed to delete document');
          }
          console.error('Failed to delete document:', error);
        }
      },
    });
  };

  const columns = [
    {
      title: 'Title',
      dataIndex: 'title',
      key: 'title',
    },
    {
      title: 'Organization',
      dataIndex: 'org_id',
      key: 'org_id',
      render: (orgId: string) => {
        const org = organizations.find((o) => o.id === orgId);
        return org?.name || orgId;
      },
    },
    {
      title: 'Owner',
      dataIndex: 'owner_id',
      key: 'owner_id',
      render: (ownerId: string) => {
        const user = users.find((u) => u.id === ownerId);
        return user?.name || ownerId;
      },
    },
    {
      title: 'Created',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => new Date(date).toLocaleDateString(),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: Document) => (
        <Space>
          <Button
            type="link"
            icon={<EyeOutlined />}
            onClick={() => handleView(record)}
          >
            View
          </Button>
          <Button
            type="link"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDelete(record.id)}
          >
            Delete
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Title level={2} style={{ color: 'white', margin: 0 }}>
          Documents
        </Title>
        <Space>
          <Select
            value={currentUserId}
            onChange={setCurrentUserId}
            style={{ width: 150 }}
            placeholder="Select User"
          >
            {users.map((user) => (
              <Select.Option key={user.id} value={user.id}>
                {user.name}
              </Select.Option>
            ))}
          </Select>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => setModalVisible(true)}
          >
            Add Document
          </Button>
        </Space>
      </div>

      <Table
        columns={columns}
        dataSource={documents}
        rowKey="id"
        loading={loading}
        pagination={{ pageSize: 10 }}
      />

      <Modal
        title="Create New Document"
        open={modalVisible}
        onCancel={() => {
          setModalVisible(false);
          form.resetFields();
        }}
        onOk={() => form.submit()}
        width={600}
      >
        <Form form={form} onFinish={handleCreate} layout="vertical">
          <Form.Item
            name="title"
            label="Title"
            rules={[{ required: true, message: 'Please enter title' }]}
          >
            <Input />
          </Form.Item>
          
          <Form.Item
            name="content"
            label="Content"
            rules={[{ required: true, message: 'Please enter content' }]}
          >
            <TextArea rows={6} />
          </Form.Item>
          
          <Form.Item
            name="org_id"
            label="Organization"
            rules={[{ required: true, message: 'Please select organization' }]}
          >
            <Select>
              {organizations.map((org) => (
                <Select.Option key={org.id} value={org.id}>
                  {org.name}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>
          
          <Form.Item
            name="owner_id"
            label="Owner"
            rules={[{ required: true, message: 'Please select owner' }]}
            initialValue={currentUserId}
          >
            <Select>
              {users.map((user) => (
                <Select.Option key={user.id} value={user.id}>
                  {user.name}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="View Document"
        open={viewModalVisible}
        onCancel={() => {
          setViewModalVisible(false);
          setSelectedDoc(null);
        }}
        footer={[
          <Button key="close" onClick={() => setViewModalVisible(false)}>
            Close
          </Button>,
        ]}
        width={600}
      >
        {selectedDoc && (
          <div>
            <Title level={4}>{selectedDoc.title}</Title>
            <p style={{ color: '#8c8c8c', whiteSpace: 'pre-wrap' }}>
              {selectedDoc.content}
            </p>
            <div style={{ marginTop: 16, color: '#8c8c8c', fontSize: '12px' }}>
              Created: {new Date(selectedDoc.created_at).toLocaleString()}
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
};

export default Documents;
