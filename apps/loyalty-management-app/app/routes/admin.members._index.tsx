// Members.tsx
import {
  LoaderFunctionArgs,
  MetaFunction,
  ShouldRevalidateFunction,
  useFetcher,
  useLoaderData,
  useNavigate,
} from 'react-router';
import Layout from '~/components/Layout/AdminLayout';
import { processAuth } from '~/services/authentication.server';
import {
  ButtonIcon,
  ButtonText,
  DataGrid,
  FilterBar,
  Pagination,
  Search,
  Section,
  Select,
  Tree,
  TreeNode,
  showNotification,
} from '@oolio-group/design-ui-react';
import styles from '~/styles/admin.members.module.css';
import {
  useCallback,
  useEffect,
  useMemo,
  useReducer,
  useRef,
  useState,
} from 'react';
import { EnrollmentSource, Member } from '~/models/members';
import { getGroups } from '~/services/groups.server';
import CreateCustomerModal from '~/components/Modals/Member/CreateMember';
import GroupModal, {
  GroupModalMode,
} from '~/components/Modals/Group/GroupModal';
import debounce from 'lodash/debounce';
import {
  BULK_CHANGE_ID,
  BULK_CHANGE_MENU_ACTIONS,
  CREATE_ID,
  EXPORT_ID,
} from '~/constants/common';
import { BulkActionModal } from '~/components/Modals/BulkAction/BulkAction';
import { ApiResponse, Status } from '~/models';
import ClientOnly from '~/components/ClientOnly/ClientOnly';
import {
  BulkChangeModalMethods,
  FilterAction,
  FilterState,
  GroupTreeNode,
} from '~/types/types';
import { createMemberColumns } from '~/components/Columns/MemberColumns';
import { useExportContext } from '~/contexts/ExportContext';
import { Group } from '~/models/groups';

export const meta: MetaFunction = () => {
  return [{ title: 'Members' }];
};

export const shouldRevalidate: ShouldRevalidateFunction = ({
  currentUrl,
  nextUrl,
}) => {
  const currentOrgId = currentUrl.searchParams.get('orgId');
  const nextOrgId = nextUrl.searchParams.get('orgId');
  if (currentOrgId != nextOrgId) {
    return true;
  }
  return false;
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request);
  const groups = await getGroups(org.id);
  const transformedGroups = groups?.map(group => {
    return { id: group.id, label: group.name, data: group } as GroupTreeNode;
  });
  const groupOptions = groups?.reduce<{ value: string; label: string }[]>(
    (acc, group) => {
      if (group.id) {
        acc.push({ value: group.id, label: group.name });
      }
      return acc;
    },
    [],
  );
  return {
    orgId: org.id,
    transformedGroups,
    groupOptions,
  };
};

export default function Members() {
  const loaderData = useLoaderData<typeof loader>();
  const { orgId } = loaderData;

  const [transformedGroups, setTransformedGroups] = useState(
    loaderData.transformedGroups,
  );
  const [groupOptions, setGroupOptions] = useState(loaderData.groupOptions);

  const navigate = useNavigate();
  const membersFetcher = useFetcher();
  const createMemberFetcher = useFetcher();
  const updateFetcher = useFetcher();
  const exportFetcher = useFetcher();
  const [, setEditingInfo] = useState<null>(null);
  const [showCustomerModal, setShowCustomerModal] = useState(false);
  const [showGroupModal, setShowGroupModal] = useState(false);
  const [selectedCustomerIds, setSelectedCustomerIds] = useState<string[]>([]);
  const [selectedGroup, setSelectedGroup] = useState<string>();
  const [message, setMessage] = useState('');
  const [groupModalMode, setGroupModalMode] =
    useState<GroupModalMode>('create');
  const [selectedGroupForModal, setSelectedGroupForModal] =
    useState<Group | null>(null);
  const [visibleFilters, setVisibleFilters] = useState(['select-filters']);
  const [cursorHistory, setCursorHistory] = useState<string[]>(['']);
  const [currentCursorIndex, setCurrentCursorIndex] = useState(0);
  const [currentPage, setCurrentPage] = useState(1);
  const bulkChangeModalRef = useRef<BulkChangeModalMethods | null>(null);
  const { startExport: startExportPolling, isExporting: isOrgExporting } =
    useExportContext();

  const isLastPage = useMemo(() => {
    const currentData = membersFetcher.data;
    // We're on the last page if:
    // 1. There's no nextCursor, OR
    // 2. nextCursor is empty string (which indicates last page in our API)
    return !currentData?.nextCursor || currentData.nextCursor === '';
  }, [membersFetcher.data]);

  const loaderRefetcher = useFetcher<typeof loader>();

  const isExporting = isOrgExporting(orgId);

  const filterReducer = (
    state: FilterState,
    action: FilterAction,
  ): FilterState => {
    switch (action.type) {
      case 'SET_FILTER':
        return { ...state, [action.filter]: action.value };
      default:
        return state;
    }
  };

  const [filters, dispatch] = useReducer(filterReducer, {
    enrollmentStatus: 'ALL',
    search: '',
  });

  const options = {
    enrollmentStatus: [
      { label: 'All Customers', value: 'ALL' },
      { label: 'Loyalty Members', value: 'LOYALTY' },
      { label: 'Regular', value: 'REGULAR' },
    ],
    enrollmentSource: [
      { label: 'Office', value: EnrollmentSource.BACK_OFFICE },
      { label: 'Loyalty App', value: EnrollmentSource.LOYALTY_APP },
      { label: 'Online Store', value: EnrollmentSource.ONLINE_STORE },
      { label: 'POS', value: EnrollmentSource.POS },
    ],
    marketingSubscriber: [
      { label: 'Yes', value: 'YES' },
      { label: 'No', value: 'NO' },
    ],
  };

  const currentMemberData =
    membersFetcher.data &&
    membersFetcher.data.items?.map((member: Member) => ({
      ...member,
      name: `${member.firstName} ${member.lastName}`,
      availableBalance: member?.balance?.availableBalance,
      marketingSubscriber: member?.preferences?.marketingEmails ? 'Yes' : 'No',
    }));

  useEffect(() => {
    if (loaderRefetcher.data) {
      setTransformedGroups(loaderRefetcher.data.transformedGroups);
      setGroupOptions(loaderRefetcher.data.groupOptions);
    }
  }, [loaderRefetcher.data]);

  useEffect(() => {
    if (updateFetcher.data && updateFetcher.state === 'idle') {
      const parsedData = updateFetcher.data as ApiResponse;
      if (parsedData?.status === Status.BAD_REQUEST) {
        showNotification({
          message: parsedData.message || 'Update failed',
          type: 'toast',
          style: 'negative',
        });
      } else {
        showNotification({
          message: 'Member updated successfully',
          type: 'toast',
          style: 'positive',
        });
      }
    }
  }, [updateFetcher.data, updateFetcher.state]);

  useEffect(() => {
    const data = createMemberFetcher.data;
    const parsedData = data as ApiResponse;
    if (parsedData?.status === Status.BAD_REQUEST) {
      showNotification({
        message: parsedData.message,
        type: 'toast',
        style: 'negative',
      });
    } else if (message && (data === null || (data && !parsedData?.status))) {
      showNotification({ message: message, type: 'toast', style: 'positive' });
      setMessage('');
    }
  }, [createMemberFetcher.data, message]);

  useEffect(() => {
    if (exportFetcher.data && exportFetcher.state === 'idle') {
      if (exportFetcher.data.jobId) {
        startExportPolling(exportFetcher.data.jobId, orgId);
      } else {
        showNotification({
          message: 'Failed to start export',
          type: 'toast',
          style: 'negative',
        });
      }
    }
  }, [exportFetcher.data, exportFetcher.state, startExportPolling, orgId]);

  const handleEdit = async (
    id: string,
    field: string,
    value: string | string[],
    currentData: Member[],
  ) => {
    try {
      // Apply optimistic update first
      if (membersFetcher.data && membersFetcher.data.items) {
        const memberIndex = membersFetcher.data.items.findIndex(
          (m: { id: string }) => m.id === id,
        );
        if (memberIndex !== -1) {
          const updatedItems = [...membersFetcher.data.items];
          const updatedMember = { ...updatedItems[memberIndex] };

          if (field === 'firstName') {
            updatedMember.firstName = value;
            updatedMember.name = `${value} ${updatedMember.lastName || ''}`;
          } else if (field === 'lastName') {
            updatedMember.lastName = value;
            updatedMember.name = `${updatedMember.firstName || ''} ${value}`;
          } else if (field === 'groupIds') {
            updatedMember.groupIds = value;
          } else {
            updatedMember[field] = value;
          }

          updatedItems[memberIndex] = updatedMember;
          membersFetcher.data = { ...membersFetcher.data, items: updatedItems };
        }
      }

      // Clear editing state
      setEditingInfo(null);

      // Handle special case for groupIds
      if (field === 'groupIds') {
        const currentMember = currentData.find(
          (member: Member) => member.id === id,
        );
        if (!currentMember) {
          showNotification({
            message: 'Member not found',
            type: 'toast',
            style: 'negative',
          });
          return;
        }

        const currentGroups = currentMember.groupIds || [];
        const newGroups = Array.isArray(value) ? value : [value];

        // Determine changes
        const groupsToAssign = newGroups.filter(
          groupId => !currentGroups.includes(groupId),
        );
        const groupsToUnassign = currentGroups.filter(
          (groupId: string) => !newGroups.includes(groupId),
        );

        // Add new groups first
        if (groupsToAssign.length > 0) {
          const assignData = {
            assignGroup: groupsToAssign.map(groupId => ({
              groupId,
              memberId: id,
            })),
            selectAll: false,
          };

          updateFetcher.submit(assignData, {
            method: 'POST',
            action: `/admin/member-group/action/extend?orgId=${orgId}`,
            encType: 'application/json',
          });
        }

        // Then remove groups
        if (groupsToUnassign.length > 0) {
          setTimeout(() => {
            const unassignData = {
              assignGroup: groupsToUnassign.map((groupId: string) => ({
                groupId,
                memberId: id,
              })),
              selectAll: false,
            };

            updateFetcher.submit(unassignData, {
              method: 'POST',
              action: `/admin/member-group/action/replace?orgId=${orgId}`,
              encType: 'application/json',
            });
          }, 500);
        }

        return;
      }

      // Handle normal field updates - ensure API calls are made
      switch (field) {
        case 'firstName':
        case 'lastName':
        case 'email':
        case 'phone': {
          updateFetcher.submit(
            { [field]: value },
            {
              method: 'POST',
              action: `/admin/members/${id}/action/update?orgId=${orgId}`,
              encType: 'application/json',
            },
          );
          break;
        }

        default: {
          showNotification({
            message: `Editing ${field} is not supported`,
            type: 'toast',
            style: 'negative',
          });
        }
      }
    } catch (error) {
      showNotification({
        message: `Error updating ${field}`,
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const debouncedSearch = useMemo(() => {
    return debounce(
      (
        value: string,
        enrollmentStatus: string,
        selectedGroup?: string,
        enrollmentSource?: string,
        marketingSubscriber?: string,
      ) => {
        if (value.length >= 3 || value.length === 0) {
          setCursorHistory(['']);
          setCurrentCursorIndex(0);
          setCurrentPage(1);
          const params = new URLSearchParams({
            orgId,
            cursor: '',
            query: encodeURIComponent(value),
            group: enrollmentStatus,
          });
          if (selectedGroup) {
            params.append('groupId', selectedGroup);
          }
          if (enrollmentSource && enrollmentSource !== 'ALL') {
            params.append('enrollmentSource', enrollmentSource);
          }
          if (marketingSubscriber) {
            const subscriberValue =
              marketingSubscriber === 'YES' ? 'true' : 'false';
            params.append('marketingSubscriber', subscriberValue);
          }
          membersFetcher.load(`/admin/members/action/get?${params.toString()}`);
        }
      },
      300,
    );
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [orgId]);

  useEffect(() => {
    debouncedSearch(
      filters.search,
      filters.enrollmentStatus,
      selectedGroup,
      filters.enrollmentSource,
      filters.marketingSubscriber,
    );
  }, [
    filters.enrollmentStatus,
    filters.enrollmentSource,
    filters.marketingSubscriber,
    selectedGroup,
    debouncedSearch,
    filters.search,
  ]);

  const handleSearchChange = (value: string) => {
    dispatch({ type: 'SET_FILTER', filter: 'search', value });
  };

  const handleNextPage = useCallback(() => {
    if (membersFetcher.state === 'loading') return;

    const currentData = membersFetcher.data || {};

    if (!currentData.nextCursor || currentData.nextCursor === '') {
      return; // Already on last page
    }

    const newHistory = [
      ...cursorHistory.slice(0, currentCursorIndex + 1),
      currentData.nextCursor,
    ];
    setCursorHistory(newHistory);
    setCurrentCursorIndex(currentCursorIndex + 1);
    setCurrentPage(prev => prev + 1);

    const params = new URLSearchParams({
      orgId,
      cursor: currentData.nextCursor,
      query: encodeURIComponent(filters.search),
      group: filters.enrollmentStatus,
    });

    if (selectedGroup) {
      params.append('groupId', selectedGroup);
    }
    if (filters.enrollmentSource && filters.enrollmentSource !== 'ALL') {
      params.append('enrollmentSource', filters.enrollmentSource);
    }
    if (filters.marketingSubscriber && filters.marketingSubscriber !== 'ALL') {
      const subscriberValue =
        filters.marketingSubscriber === 'YES' ? 'true' : 'false';
      params.append('marketingSubscriber', subscriberValue);
    }
    membersFetcher.load(`/admin/members/action/get?${params.toString()}`);
  }, [
    membersFetcher,
    cursorHistory,
    currentCursorIndex,
    filters.search,
    orgId,
    filters.enrollmentStatus,
    filters.enrollmentSource,
    filters.marketingSubscriber,
    selectedGroup,
  ]);

  const handlePrevPage = useCallback(() => {
    if (currentPage <= 1 || membersFetcher.state === 'loading') return;

    const prevIndex = currentCursorIndex - 1;
    if (prevIndex < 0) return;

    const prevCursor = cursorHistory[prevIndex];
    setCurrentCursorIndex(prevIndex);
    setCurrentPage(prev => prev - 1);
    const params = new URLSearchParams({
      orgId,
      cursor: prevCursor,
      query: encodeURIComponent(filters.search),
      group: filters.enrollmentStatus,
    });
    if (selectedGroup) {
      params.append('groupId', selectedGroup);
    }
    if (filters.enrollmentSource && filters.enrollmentSource !== 'ALL') {
      params.append('enrollmentSource', filters.enrollmentSource);
    }
    if (filters.marketingSubscriber && filters.marketingSubscriber !== 'ALL') {
      const subscriberValue =
        filters.marketingSubscriber === 'YES' ? 'true' : 'false';
      params.append('marketingSubscriber', subscriberValue);
    }
    membersFetcher.load(`/admin/members/action/get?${params.toString()}`);
  }, [
    membersFetcher,
    currentPage,
    cursorHistory,
    currentCursorIndex,
    filters.search,
    orgId,
    filters.enrollmentStatus,
    filters.enrollmentSource,
    filters.marketingSubscriber,
    selectedGroup,
  ]);

  const onClickMember = useCallback(
    (row: Member) => {
      navigate(`/admin/members/${row.id}?orgId=${orgId}`);
    },
    [navigate, orgId],
  );

  const onBulkChangeClick = (id: BULK_CHANGE_ID, selectAll = false) => {
    bulkChangeModalRef.current?.open(id, selectAll);
  };

  const handleExport = async () => {
    try {
      const exportParams: Record<string, string | boolean | string[]> = {};
      if (filters.enrollmentStatus !== 'ALL') {
        exportParams.customerType = filters.enrollmentStatus;
      }
      if (selectedGroup) {
        exportParams.groups = [selectedGroup];
      }
      if (filters.enrollmentSource && filters.enrollmentSource !== 'ALL') {
        exportParams.enrollmentSource = filters.enrollmentSource;
      }
      if (
        filters.marketingSubscriber &&
        filters.marketingSubscriber !== 'ALL'
      ) {
        exportParams.marketingSubscriber =
          filters.marketingSubscriber === 'YES';
      }

      exportFetcher.submit(exportParams, {
        method: 'POST',
        action: `/admin/members/export?orgId=${orgId}`,
        encType: 'application/json',
      });
    } catch (error) {
      showNotification({
        message: 'Failed to start export',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  const refreshMembers = () => {
    const params = new URLSearchParams({ orgId });

    loaderRefetcher.load(`/admin/members?orgId=${orgId}`);
    // Reload groups from the backend
    membersFetcher.load(`/admin/members?${params.toString()}`);

    // Also re-trigger member search
    debouncedSearch(
      filters.search,
      filters.enrollmentStatus,
      selectedGroup,
      filters.enrollmentSource,
      filters.marketingSubscriber,
    );
  };

  useEffect(() => {
    refreshMembers();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [orgId]);

  const handleTreeAction = (actionId: string, node: TreeNode) => {
    const groupId = node.id;
    const group = transformedGroups?.find(g => g.id === groupId)?.data;
    if (!group) {
      showNotification({
        message: 'Group not found',
        type: 'toast',
        style: 'negative',
      });
      return;
    }
    if (actionId === 'atn-updateGroup') {
      setSelectedGroupForModal(group);
      setGroupModalMode('update');
      setShowGroupModal(true);
    } else if (actionId === 'atn-deleteGroup') {
      setSelectedGroupForModal(group);
      setGroupModalMode('delete');
      setShowGroupModal(true);
    }
  };

  const resetGroupModal = () => {
    setShowGroupModal(false);
    setGroupModalMode('create');
    setSelectedGroupForModal(null);
  };

  const columns = createMemberColumns({
    setEditingInfo,
    handleEdit,
    groupOptions,
    onClickMember,
    currentMemberData,
  });

  return (
    <Layout data-test-id="layout-members" title="Members">
      <ClientOnly>
        <Section id="members-section" layoutWidth="full">
          <div className={styles.searchContainer}>
            <Search
              id="members-search"
              placeholder="Search for members by name or phone number..."
              value={filters.search}
              onChange={handleSearchChange}
            />
            {selectedCustomerIds.length > 0 ? (
              <ButtonText
                label={`Options (${selectedCustomerIds.length})`}
                height={44}
                buttonStyle="neutral"
                actions={BULK_CHANGE_MENU_ACTIONS.map(action => ({
                  id: action.id,
                  label: action.label,
                  action: () =>
                    onBulkChangeClick(action.id as BULK_CHANGE_ID, false),
                }))}
              />
            ) : (
              <ButtonText
                label="Create"
                height={44}
                buttonStyle="positive"
                actions={[
                  {
                    id: CREATE_ID.createMember,
                    label: 'Create Member',
                    action: () => {
                      setShowCustomerModal(true);
                    },
                  },
                  {
                    id: CREATE_ID.createGroup,
                    label: 'Create Group',
                    action: () => {
                      setGroupModalMode('create');
                      setSelectedGroupForModal(null);
                      setShowGroupModal(true);
                    },
                  },
                ]}
              />
            )}
            <ButtonIcon
              icon="ellipsis-h"
              size={44}
              buttonStyle="neutral"
              actions={[
                {
                  id: EXPORT_ID.exportMembers,
                  label: 'Export Members',
                  action: handleExport,
                },
              ]}
              loading={isExporting}
            />
          </div>
          <FilterBar
            visibleFilters={visibleFilters}
            onChangeVisibleFilters={setVisibleFilters}
          >
            {Object.entries(options).map(([key, opts]) => (
              <Select
                key={key}
                mode="filter"
                id={`select-${key}`}
                title={key
                  .replace(/([A-Z])/g, ' $1')
                  .replace(/^./, str => str.toUpperCase())}
                options={opts}
                value={filters[key]}
                onChange={value =>
                  dispatch({
                    type: 'SET_FILTER',
                    filter: key,
                    value: value as string,
                  })
                }
                onRemove={() => {
                  dispatch({ type: 'SET_FILTER', filter: key, value: '' });
                  setVisibleFilters(prev =>
                    prev.filter(id => id !== `select-${key}`),
                  );
                }}
              />
            ))}
          </FilterBar>
          <div className={styles.container}>
            <div className={styles.groupsContainer}>
              <Tree
                name="Groups"
                nodes={transformedGroups ?? []}
                searchable
                fixedNodes={[{ id: 'ALL', label: 'All groups' }]}
                onClick={value => {
                  if (value === 'ALL') {
                    setSelectedGroup(undefined);
                  } else {
                    setSelectedGroup(
                      selectedGroup === value ? undefined : value,
                    );
                  }
                }}
                actions={[
                  {
                    id: 'atn-updateGroup',
                    label: 'Update Group',
                    action: (node: TreeNode) =>
                      handleTreeAction('atn-updateGroup', node),
                  },
                  {
                    id: 'atn-deleteGroup',
                    label: 'Delete Group',
                    action: (node: TreeNode) =>
                      handleTreeAction('atn-deleteGroup', node),
                  },
                ]}
                onRearrange={() => {}}
                onClickCreate={() => {
                  setGroupModalMode('create');
                  setSelectedGroupForModal(null);
                  setShowGroupModal(true);
                }}
              />
            </div>
            <div className={styles.gridContainer}>
              <DataGrid
                data={currentMemberData ?? []}
                id="members"
                loading={membersFetcher.state === 'loading'}
                options={{
                  title: 'Members',
                  defaultPinning: { right: ['action'] },
                  hiding: true,
                  pagination: { pageSize: 50 },
                  defaultColumns: { marketingSubscriber: false, code: false },
                  filtering: true,
                  sorting: true,
                  rearranging: true,
                  resizing: true,
                  selectOptions: {
                    mode: 'multiple',
                    selectedRowIds: selectedCustomerIds,
                    allRowsSelected: false,
                    onSelectAllRows: () => {
                      onBulkChangeClick(BULK_CHANGE_ID.assignGroups, true);
                    },
                    onChange(selectedRowIds) {
                      const uniqueIds = new Set([...selectedRowIds]);
                      setSelectedCustomerIds([...uniqueIds]);
                    },
                  },
                }}
                columns={columns}
              />
              <div className={styles.paginationContainer}>
                <Pagination
                  onClickPrev={handlePrevPage}
                  onClickNext={handleNextPage}
                  disableNext={isLastPage || membersFetcher.state === 'loading'}
                  disablePrev={
                    currentPage <= 1 || membersFetcher.state === 'loading'
                  }
                  loading={membersFetcher.state === 'loading'}
                  pageSize={50}
                  dataSize={50 * currentPage}
                  currentPage={currentPage}
                />
              </div>
            </div>
          </div>
        </Section>
        <CreateCustomerModal
          onHide={() => setShowCustomerModal(false)}
          showCustomerModal={showCustomerModal}
          orgId={orgId}
        />
        <GroupModal
          show={showGroupModal}
          onHide={resetGroupModal}
          orgId={orgId}
          mode={groupModalMode}
          selectedGroup={selectedGroupForModal}
          onSuccess={refreshMembers}
        />
        <BulkActionModal
          ref={bulkChangeModalRef}
          groups={groupOptions}
          selectedCustomerIds={selectedCustomerIds}
          orgId={orgId}
          onActionComplete={() => {
            setSelectedCustomerIds([]);
            setSelectedGroup(undefined);
            refreshMembers();
          }}
        />
      </ClientOnly>
    </Layout>
  );
}
