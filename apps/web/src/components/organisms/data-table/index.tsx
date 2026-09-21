import {
  type ColumnDef,
  flexRender,
  getCoreRowModel,
  useReactTable,
} from '@tanstack/react-table'
import { Skeleton } from '@/components/atoms/skeleton'
import { Text } from '@/components/atoms/text'
import styles from '@/components/organisms/data-table/data-table.module.css'

export function DataTable<TData>({
  columns,
  data,
  emptyMessage,
  loading = false,
}: {
  columns: Array<ColumnDef<TData, unknown>>
  data: TData[]
  emptyMessage: string
  loading?: boolean
}) {
  const table = useReactTable({
    columns,
    data,
    getCoreRowModel: getCoreRowModel(),
  })

  return (
    <div className={styles.scroller}>
      <table className={styles.table}>
        <thead>
          {table.getHeaderGroups().map((group) => (
            <tr key={group.id}>
              {group.headers.map((header) => (
                <th key={header.id} scope='col'>
                  {header.isPlaceholder
                    ? null
                    : flexRender(
                        header.column.columnDef.header,
                        header.getContext(),
                      )}
                </th>
              ))}
            </tr>
          ))}
        </thead>
        <tbody>
          {loading
            ? Array.from({ length: 5 }, (_, index) => (
                <tr key={`skeleton-${index.toString()}`}>
                  {columns.map((_, columnIndex) => (
                    <td key={`skeleton-cell-${columnIndex.toString()}`}>
                      <Skeleton className={styles.skeleton} />
                    </td>
                  ))}
                </tr>
              ))
            : table.getRowModel().rows.map((row) => (
                <tr key={row.id}>
                  {row.getVisibleCells().map((cell) => (
                    <td key={cell.id}>
                      {flexRender(
                        cell.column.columnDef.cell,
                        cell.getContext(),
                      )}
                    </td>
                  ))}
                </tr>
              ))}
        </tbody>
      </table>
      {!loading && data.length === 0 ? (
        <div className={styles.empty}>
          <span aria-hidden='true' />
          <Text typographyWeight='medium'>{emptyMessage}</Text>
        </div>
      ) : null}
    </div>
  )
}
