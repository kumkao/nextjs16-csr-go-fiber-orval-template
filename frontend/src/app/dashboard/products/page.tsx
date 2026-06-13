'use client';

import { useMemo, useState } from 'react';
import Link from 'next/link';
import { Button, Container, Group, Paper, Stack, Text, TextInput, Title } from '@mantine/core';
import { DataTable } from 'mantine-datatable';

type ProductRow = {
  id: number;
  name: string;
  sku: string;
  createdAt: string;
};

const PAGE_SIZES = [10, 20, 50];

export default function ProductsPage() {
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(20);
  const [search, setSearch] = useState('');
  const [sortStatus, setSortStatus] = useState<{ columnAccessor: string; direction: 'asc' | 'desc' }>({
    columnAccessor: 'createdAt',
    direction: 'desc',
  });

  const records = useMemo<ProductRow[]>(() => {
    const rows: ProductRow[] = [
      { id: 1, name: 'Box', sku: 'BOX-001', createdAt: new Date().toISOString() },
      { id: 2, name: 'Pallet', sku: 'PAL-002', createdAt: new Date().toISOString() },
      { id: 3, name: 'Label Roll', sku: 'LBL-003', createdAt: new Date().toISOString() },
    ];

    return rows.filter((row) => row.name.toLowerCase().includes(search.toLowerCase()));
  }, [search]);

  return (
    <Container size="xl" py="xl">
      <Paper radius="lg" shadow="md" p="xl" withBorder>
        <Stack gap="md">
          <Group justify="space-between">
            <div>
              <Title order={1}>Products</Title>
              <Text c="dimmed">Placeholder table wired for generated hooks later.</Text>
            </div>
            <Button component={Link} href="/dashboard">
              Back
            </Button>
          </Group>

          <TextInput placeholder="Search products" value={search} onChange={(event) => setSearch(event.currentTarget.value)} />

          <DataTable
            withTableBorder
            highlightOnHover
            records={records}
            totalRecords={records.length}
            recordsPerPage={limit}
            page={page}
            onPageChange={setPage}
            recordsPerPageOptions={PAGE_SIZES}
            onRecordsPerPageChange={(size) => {
              setLimit(size);
              setPage(1);
            }}
            fetching={false}
            sortStatus={sortStatus}
            onSortStatusChange={setSortStatus}
            columns={[
              { accessor: 'id', title: 'ID', sortable: true, width: 80 },
              { accessor: 'name', title: 'Name', sortable: true },
              { accessor: 'sku', title: 'SKU' },
              {
                accessor: 'createdAt',
                title: 'Created',
                sortable: true,
                render: ({ createdAt }) => new Date(createdAt).toLocaleDateString(),
              },
            ]}
          />
        </Stack>
      </Paper>
    </Container>
  );
}
