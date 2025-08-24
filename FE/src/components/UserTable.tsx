import React from 'react';
import {
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  IconButton,
  Tooltip,
  CircularProgress,
  Alert,
  Box,
  Typography,
  Chip,
  Avatar,
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { userApi } from '../services/api';
import { User } from '../types';

interface UserTableProps {
  searchTerm: string;
  onSuccess: (message: string, severity?: 'success' | 'error' | 'warning' | 'info') => void;
}

const UserTable: React.FC<UserTableProps> = ({ searchTerm, onSuccess }) => {
  const queryClient = useQueryClient();

  // Fetch users with React Query
  const {
    data: users = [],
    isLoading,
    isError,
    error,
  } = useQuery({
    queryKey: ['users'],
    queryFn: userApi.getUsers,
  });

  // Delete user mutation
  const deleteUserMutation = useMutation({
    mutationFn: userApi.deleteUser,
    onSuccess: () => {
      // Invalidate and refetch users
      queryClient.invalidateQueries({ queryKey: ['users'] });
      onSuccess('User deleted successfully!');
    },
    onError: (error: Error) => {
      onSuccess('Failed to delete user. Please try again.', 'error');
    },
  });

  const handleDeleteUser = (id: number, name: string): void => {
    if (window.confirm(`Are you sure you want to delete ${name}?`)) {
      deleteUserMutation.mutate(id);
    }
  };

  // Filter users based on search term
  const filteredUsers = users.filter((user: User) =>
    user.name.toLowerCase().includes(searchTerm.toLowerCase())
  );

  if (isLoading) {
    return (
      <Box 
        display="flex" 
        flexDirection="column"
        alignItems="center" 
        justifyContent="center" 
        p={6}
        sx={{
          background: 'rgba(255, 255, 255, 0.7)',
          borderRadius: '16px',
          backdropFilter: 'blur(10px)',
          border: '1px solid rgba(255, 255, 255, 0.8)',
        }}
      >
        <CircularProgress 
          size={60} 
          sx={{ 
            color: '#6366f1',
            mb: 2,
            filter: 'drop-shadow(0 4px 8px rgba(99, 102, 241, 0.3))'
          }} 
        />
        <Typography variant="h6" color="textSecondary" sx={{ fontWeight: 500 }}>
          Loading users...
        </Typography>
      </Box>
    );
  }

  if (isError) {
    return (
      <Alert 
        severity="error" 
        sx={{ 
          mt: 2,
          borderRadius: '12px',
          border: '1px solid rgba(239, 68, 68, 0.2)',
          background: 'rgba(239, 68, 68, 0.05)',
          backdropFilter: 'blur(10px)',
        }}
      >
        Error loading users: {error?.message || 'Unknown error occurred'}
      </Alert>
    );
  }

  if (filteredUsers.length === 0) {
    return (
      <Box 
        textAlign="center" 
        p={6}
        sx={{
          background: 'rgba(255, 255, 255, 0.7)',
          borderRadius: '16px',
          backdropFilter: 'blur(10px)',
          border: '1px solid rgba(255, 255, 255, 0.8)',
        }}
      >
        <Typography variant="h6" color="textSecondary" sx={{ mb: 1, fontWeight: 500 }}>
          {searchTerm ? '🔍 No users found' : '📭 No users available'}
        </Typography>
        <Typography variant="body2" color="textSecondary">
          {searchTerm ? 'Try adjusting your search terms.' : 'Start by adding some users to the system.'}
        </Typography>
      </Box>
    );
  }

  return (
    <TableContainer 
      component={Paper} 
      variant="outlined"
      sx={{
        borderRadius: '16px',
        overflow: 'hidden',
        background: 'linear-gradient(135deg, #ffffff 0%, #f8fafc 100%)',
        border: '1px solid rgba(255, 255, 255, 0.8)',
        boxShadow: `
          0 8px 32px rgba(0, 0, 0, 0.1),
          0 4px 16px rgba(0, 0, 0, 0.05),
          inset 0 1px 0 rgba(255, 255, 255, 0.8)
        `,
      }}
    >
      <Table>
        <TableHead>
          <TableRow sx={{
            background: 'linear-gradient(135deg, rgba(99, 102, 241, 0.05) 0%, rgba(139, 92, 246, 0.05) 100%)',
          }}>
            <TableCell sx={{ 
              fontWeight: 700, 
              color: '#6366f1',
              background: 'rgba(99, 102, 241, 0.05)',
              borderBottom: '2px solid rgba(99, 102, 241, 0.2)',
              fontSize: '0.95rem',
            }}>
              ID
            </TableCell>
            <TableCell sx={{ 
              fontWeight: 700, 
              color: '#6366f1',
              background: 'rgba(99, 102, 241, 0.05)',
              borderBottom: '2px solid rgba(99, 102, 241, 0.2)',
              fontSize: '0.95rem',
            }}>
              User
            </TableCell>
            <TableCell sx={{ 
              fontWeight: 700, 
              color: '#6366f1',
              background: 'rgba(99, 102, 241, 0.05)',
              borderBottom: '2px solid rgba(99, 102, 241, 0.2)',
              fontSize: '0.95rem',
            }}>
              Contact
            </TableCell>
            <TableCell sx={{ 
              fontWeight: 700, 
              color: '#6366f1',
              background: 'rgba(99, 102, 241, 0.05)',
              borderBottom: '2px solid rgba(99, 102, 241, 0.2)',
              fontSize: '0.95rem',
            }}>
              Company
            </TableCell>
            <TableCell align="center" sx={{ 
              fontWeight: 700, 
              color: '#6366f1',
              background: 'rgba(99, 102, 241, 0.05)',
              borderBottom: '2px solid rgba(99, 102, 241, 0.2)',
              fontSize: '0.95rem',
            }}>
              Actions
            </TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {filteredUsers.map((user: User, index: number) => (
            <TableRow 
              key={user.id} 
              hover
              sx={{
                transition: 'all 0.2s ease-in-out',
                '&:hover': {
                  background: 'rgba(99, 102, 241, 0.02)',
                  transform: 'scale(1.01)',
                  boxShadow: '0 4px 12px rgba(0, 0, 0, 0.05)',
                },
                '&:nth-of-type(even)': {
                  background: 'rgba(99, 102, 241, 0.01)',
                }
              }}
            >
              <TableCell sx={{ 
                fontWeight: 600,
                color: '#6366f1',
                fontSize: '0.9rem',
              }}>
                #{user.id}
              </TableCell>
              <TableCell>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                  <Avatar 
                    sx={{ 
                      width: 40, 
                      height: 40,
                      background: `linear-gradient(135deg, ${index % 2 === 0 ? '#6366f1' : '#ec4899'} 0%, ${index % 2 === 0 ? '#818cf8' : '#f472b6'} 100%)`,
                      boxShadow: '0 4px 12px rgba(0, 0, 0, 0.15)',
                      fontSize: '1rem',
                      fontWeight: 700,
                    }}
                  >
                    {user.name.charAt(0).toUpperCase()}
                  </Avatar>
                  <Box>
                    <Typography variant="body1" sx={{ fontWeight: 600, color: '#1e293b' }}>
                      {user.name}
                    </Typography>
                    <Chip 
                      label="Active" 
                      size="small" 
                      color="success" 
                      variant="outlined"
                      sx={{ 
                        height: '20px',
                        fontSize: '0.7rem',
                        borderRadius: '10px',
                      }}
                    />
                  </Box>
                </Box>
              </TableCell>
              <TableCell>
                <Box>
                  <Typography variant="body2" sx={{ color: '#6366f1', fontWeight: 500 }}>
                    {user.email}
                  </Typography>
                  <Typography variant="caption" color="textSecondary">
                    {user.company?.bs || 'No business info'}
                  </Typography>
                </Box>
              </TableCell>
              <TableCell>
                <Box>
                  <Typography variant="body2" sx={{ fontWeight: 500, color: '#1e293b' }}>
                    {user.company?.name || 'N/A'}
                  </Typography>
                  <Typography variant="caption" color="textSecondary">
                    {user.company?.catchPhrase || 'No description'}
                  </Typography>
                </Box>
              </TableCell>
              <TableCell align="center">
                <Tooltip title="Delete User" arrow>
                  <IconButton
                    color="error"
                    onClick={() => handleDeleteUser(user.id, user.name)}
                    disabled={deleteUserMutation.isPending}
                    size="medium"
                    sx={{
                      borderRadius: '10px',
                      transition: 'all 0.3s cubic-bezier(0.4, 0, 0.2, 1)',
                      background: 'rgba(239, 68, 68, 0.05)',
                      border: '1px solid rgba(239, 68, 68, 0.2)',
                      '&:hover': {
                        background: 'rgba(239, 68, 68, 0.1)',
                        border: '1px solid rgba(239, 68, 68, 0.4)',
                        transform: 'scale(1.1)',
                        boxShadow: '0 4px 12px rgba(239, 68, 68, 0.3)',
                      },
                      '&:disabled': {
                        background: 'rgba(203, 213, 225, 0.1)',
                        border: '1px solid rgba(203, 213, 225, 0.2)',
                        transform: 'none',
                        boxShadow: 'none',
                      },
                    }}
                  >
                    <DeleteIcon />
                  </IconButton>
                </Tooltip>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
};

export default UserTable;
