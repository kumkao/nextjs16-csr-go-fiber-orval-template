'use client';

import Link from 'next/link';
import { Button, Container, Paper, Stack, Text, Title } from '@mantine/core';
import { useAuthStore } from '@/stores/authStore';

export default function DashboardPage() {
  const user = useAuthStore((state) => state.user);

  return (
    <Container size="md" py="xl">
      <Paper radius="lg" shadow="md" p="xl" withBorder>
        <Stack gap="md">
          <Title order={1}>Dashboard</Title>
          <Text>{user ? `Signed in as ${user.username}` : 'No user loaded yet.'}</Text>
          <Button component={Link} href="/dashboard/products">
            View products
          </Button>
        </Stack>
      </Paper>
    </Container>
  );
}
