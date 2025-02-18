import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { MetaFunction, useFetcher, useLoaderData } from '@remix-run/react';
import {
  InputColor,
  InputToggle,
  MessageStatus,
  Pagination,
  Search,
  Section,
  SelectFile,
  Switch,
} from '@oolio-group/design-ui-react';
import Layout from '../components/Layout/Layout';
import { json, LoaderFunctionArgs, ActionFunction } from '@remix-run/node';
import {
  getFeedbackSetting,
  updateFeedbackSetting,
} from '~/services/feedback.server';
import { jsonWithError, jsonWithSuccess } from 'remix-toast';
import {
  FeedbackLocationSetting,
  FeedbackSetting,
  UpdateFeedbackSettingType,
} from '~/types/feedback';
import { processAuth } from '~/services/authentication.server';
import { SSO_LOGOUT_URL } from '~/config.server';
import { getLocationsFromOOM } from '~/services/oom.server';
import styles from '../styles/settings.module.css';
import Loading from '~/components/Loading/Loading';
import Preview from '~/components/Preview/Preview';
import isEqual from 'lodash.isequal';

const COLUMN_WIDTHS = '50px 1fr';
const pageSize = 10;

interface FormData {
  color: string;
  logoUrl: string;
  imageData: string;
  logoName: string;
  smsEnabled: boolean;
  emailEnabled: boolean;
}

function encodeImageToBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.readAsDataURL(file);
    reader.onloadend = () => {
      const base64String = reader?.result as string;
      resolve(base64String);
    };

    reader.onerror = error => {
      reject(error);
    };
  });
}

export async function loader({ params, request }: LoaderFunctionArgs) {
  const orgId = params.orgId as string;
  const { org, user } = await processAuth(request, params);
  const [settingRes, oomLocationRes] = await Promise.all([
    getFeedbackSetting(orgId),
    getLocationsFromOOM(orgId),
  ]);

  if (settingRes?.errMes || oomLocationRes?.errMes) {
    const message = settingRes.errMes || (oomLocationRes.errMes as string);
    return jsonWithError(
      {
        setting: settingRes.data as FeedbackSetting,
        orgId,
        org,
        user,
        logoutUrl: SSO_LOGOUT_URL,
        oomLocations: oomLocationRes?.data,
      },
      message,
    );
  }
  return json({
    setting: settingRes.data,
    orgId,
    user,
    org,
    logoutUrl: SSO_LOGOUT_URL,
    oomLocations: oomLocationRes?.data,
  });
}

export const action: ActionFunction = async ({ request, params }) => {
  const orgId = params.orgId as string;
  const body = await request.json();
  const {
    imageData,
    color,
    locations,
    logoUrl,
    logoName,
    notificationEnabled,
    actionType,
    smsEnabled,
    emailEnabled,
  } = body;

  const errMess = await updateFeedbackSetting(orgId, {
    imageData,
    color,
    locations,
    logoUrl,
    logoName,
    notificationEnabled,
    actionType,
    smsEnabled,
    emailEnabled,
  });
  if (errMess) {
    return jsonWithError(null, errMess);
  }
  return jsonWithSuccess(null, 'Settings updated successfully');
};

export const meta: MetaFunction = () => {
  return [{ title: 'Settings | Oolio Feedback' }];
};

export default function Settings() {
  const { setting, org, user, logoutUrl, oomLocations } =
    useLoaderData<typeof loader>();
  const fetcher = useFetcher();
  const [form, setForm] = useState<FormData>({
    logoUrl: setting?.logoUrl,
    color: setting?.color,
    imageData: '',
    logoName: setting?.logoName,
    emailEnabled: Boolean(setting?.emailEnabled),
    smsEnabled: Boolean(setting?.smsEnabled),
  });
  const originalFormDataRef = useRef<FormData | undefined>();
  const [file, setFile] = useState<File | null>();
  const [searchText, setSearchText] = useState('');
  const [activeLocationMaps, setActiveLocationMaps] = useState<
    Record<string, boolean>
  >({});
  const originalActiveLocationMapsRef = useRef<
    Record<string, boolean> | undefined
  >();

  const [isSubmittingNotificationState, setIsSubmittingNotificationState] =
    useState(false);
  const [notificationEnabled, setNotificationEnabled] = useState(
    setting?.notificationEnabled,
  );

  const activatedLocations = useMemo(() => {
    return (setting?.locations || []).filter(location => location.enabled);
  }, [setting?.locations]);
  const [currentPage, setCurrentPage] = useState(1);

  const filteredLocations = useMemo(() => {
    return (oomLocations || []).filter(location =>
      location.name?.toLowerCase().includes(searchText.toLowerCase()),
    );
  }, [oomLocations, searchText]);

  const handleToggle = (locationId: string, state: boolean) => {
    setActiveLocationMaps(prevLocations => ({
      ...prevLocations,
      [locationId]: state,
    }));
  };

  const locationSettingMaps = useMemo(() => {
    return (setting?.locations || []).reduce((acc, location) => {
      return {
        ...acc,
        [location.id]: location,
      };
    }, {} as Record<string, FeedbackLocationSetting>);
  }, [setting.locations]);

  const onChange = useCallback(
    (key: keyof FormData, value: string | boolean) => {
      setForm(prev => ({
        ...prev,
        [key]: value,
      }));
    },
    [],
  );

  const handleSaveSetting = useCallback(async () => {
    let base64data = '';
    if (file) {
      base64data = await encodeImageToBase64(file);
    }

    const updatedLocations = oomLocations.map(location => {
      return {
        ...locationSettingMaps[location.id],
        id: location.id,
        name: location.name,
        enabled: activeLocationMaps[location.id],
      };
    });

    fetcher.submit(
      {
        color: form.color,
        logoUrl: form.logoUrl,
        logoName: file ? file.name : (form.logoName as string),
        imageData: base64data,
        locations: updatedLocations,
        notificationEnabled: notificationEnabled,
        smsEnabled: form.smsEnabled,
        emailEnabled: form.emailEnabled,
      },
      {
        method: 'POST',
        encType: 'application/json',
      },
    );
  }, [
    activeLocationMaps,
    fetcher,
    file,
    form.color,
    form.emailEnabled,
    form.logoName,
    form.logoUrl,
    form.smsEnabled,
    locationSettingMaps,
    notificationEnabled,
    oomLocations,
  ]);

  const onChangeImage = useCallback(
    async (event: React.ChangeEvent<HTMLInputElement>) => {
      const selectedFile = event?.target?.files?.[0];
      if (selectedFile) {
        const imageUrl = URL.createObjectURL(selectedFile);
        setFile(selectedFile);
        onChange('logoUrl', imageUrl);
      }
    },
    [onChange],
  );

  const onRemoveImage = useCallback(() => {
    setFile(null);
    setForm(pre => {
      return { ...pre, logoUrl: '', logoName: '' };
    });
  }, []);

  const onSubmitNotificationState = useCallback(
    (state: boolean) => {
      fetcher.submit(
        {
          actionType: UpdateFeedbackSettingType.NOTIFICATION_STATE,
          notificationEnabled: state,
        },
        {
          method: 'POST',
          encType: 'application/json',
        },
      );
      setIsSubmittingNotificationState(true);
    },
    [fetcher],
  );

  const handleSubmit = useCallback(() => {
    handleSaveSetting();
    setIsSubmittingNotificationState(false);
  }, [handleSaveSetting]);

  const hasDataChanged = useMemo(() => {
    const hasSettingChange = !isEqual(form, originalFormDataRef.current);
    const hasLocationChange = !isEqual(
      activeLocationMaps,
      originalActiveLocationMapsRef.current,
    );
    return hasSettingChange || hasLocationChange;
  }, [form, activeLocationMaps]);

  const storeName = useMemo(() => oomLocations?.[0]?.name, [oomLocations]);

  useEffect(() => {
    if (isSubmittingNotificationState || !setting) return;
    const locationMap = (setting.locations || []).reduce((acc, location) => {
      return {
        ...acc,
        [location.id]: location.enabled,
      };
    }, {} as Record<string, boolean>);
    setActiveLocationMaps(locationMap);
    const formData = {
      logoUrl: setting.logoUrl,
      color: setting.color,
      imageData: '',
      logoName: setting.logoName,
      emailEnabled: setting.emailEnabled,
      smsEnabled: setting.smsEnabled,
    };
    setForm(formData);
    originalActiveLocationMapsRef.current = locationMap;
    originalFormDataRef.current = formData;
  }, [isSubmittingNotificationState, setting]);

  useEffect(() => {
    if (!setting) return;
    setNotificationEnabled(setting?.notificationEnabled);
  }, [notificationEnabled, setting]);

  const loading = fetcher.state === 'submitting' || fetcher.state === 'loading';

  const paginatedFeedbacks = filteredLocations.slice(
    (currentPage - 1) * pageSize,
    currentPage * pageSize,
  );

  const showDeliveryMessage = useMemo(() => {
    return notificationEnabled && activatedLocations.length > 0;
  }, [activatedLocations.length, notificationEnabled]);

  const notificationState = useMemo(() => {
    if (activatedLocations?.length == 0) {
      return null;
    }
    const icon = notificationEnabled ? 'active' : 'error';
    const message = notificationEnabled
      ? `Feedback is currently being collected from customers. Press "Pause
Feedback" if you'd like to pause this.`
      : `Start gathering customer feedback by pressing "Enable" below.
Customers will receive emails to share their thoughts on recent orders.`;

    const style = notificationEnabled ? 'positive' : 'negative';

    return (
      <Loading loading={loading} width={540} height={200}>
        <MessageStatus
          title=""
          id="message-enable-send-notification"
          icon={icon}
          message={message}
          style={style}
          containerStyles={styles.messageContainer}
          link={{
            label: notificationEnabled ? 'Pause Feedback' : 'Enable Feedback',
            onClick: () => onSubmitNotificationState(!notificationEnabled),
          }}
        />
      </Loading>
    );
  }, [
    activatedLocations?.length,
    notificationEnabled,
    loading,
    onSubmitNotificationState,
  ]);

  return (
    <Layout
      title="Settings"
      btnSave={{
        action: handleSubmit,
        loading: loading,
        disabled: !hasDataChanged,
      }}
      org={org}
      user={user}
      logoutUrl={logoutUrl}
    >
      <div className={styles.messageGroup}>
        {activatedLocations.length == 0 && (
          <MessageStatus
            title=""
            id="message-enable-location"
            icon="error"
            message="You must activate at least one location to collect customer feedback."
            style="negative"
            containerStyles={styles.messageEnableLocationContainer}
            link={{
              label: 'Enable Feedback',
              onClick: () => {},
            }}
          />
        )}
        {notificationState}
      </div>
      {showDeliveryMessage ? (
        <Section
          id="messaging"
          title="Message Delivery"
          subtitle="Choose how the feedback link message is delivered to your customers."
        >
          <Loading loading={loading} width={800} height={200}>
            <InputToggle
              type="switch"
              id="delivery-sms"
              title="Send via SMS"
              subtitle="When enabled, customers will receive the feedback link via SMS after their order is completed."
              onToggle={state => onChange('smsEnabled', state == 'on')}
              state={form.smsEnabled ? 'on' : 'off'}
              containerStyles="fullWidth"
            />
            <InputToggle
              type="switch"
              id="delivery-email"
              title="Send via Email"
              subtitle="When enabled, customers will receive the feedback link via Email after their order is completed."
              onToggle={state => onChange('emailEnabled', state == 'on')}
              state={form.emailEnabled ? 'on' : 'off'}
              containerStyles="fullWidth"
            />
          </Loading>
        </Section>
      ) : null}
      <Section
        id="section-settings"
        title="Locations"
        subtitle="Select locations that you wish to collect feedback from."
      >
        <div>
          <Search
            id="search-responses"
            placeholder="Search for locations by name..."
            value={searchText}
            onChange={setSearchText}
          />
        </div>
        <div
          className={`tableHeader ${styles.header}`}
          style={{ gridTemplateColumns: COLUMN_WIDTHS }}
        >
          <div />
          <p className="tableHeaderText">Location</p>
        </div>
        <Loading loading={loading} width={800} height={400}>
          {paginatedFeedbacks.map(location => {
            const isActive = activeLocationMaps[location.id];
            return (
              <div
                key={`settings-location-${location.id}`}
                className={`tableRow ${styles.row}`}
                style={{ gridTemplateColumns: COLUMN_WIDTHS }}
              >
                <Switch
                  id={`switch-${location.id}`}
                  toggled={isActive}
                  onToggle={() => handleToggle(location.id, !isActive)}
                />
                <h3>{location.name}</h3>
              </div>
            );
          })}
          {filteredLocations.length > 10 && (
            <Pagination
              currentPage={currentPage}
              itemName="Responses"
              pageSize={pageSize}
              dataSize={filteredLocations.length}
              onClickPrev={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
              onClickNext={() =>
                setCurrentPage(prev =>
                  Math.min(
                    prev + 1,
                    Math.ceil(filteredLocations.length / pageSize),
                  ),
                )
              }
            />
          )}
        </Loading>
      </Section>
      <Section
        id="section-settings"
        title="Customisation"
        subtitle="Customise how you wish your feedback app to look like."
      >
        <Loading loading={loading} width={800} height={200}>
          <div className="formRow">
            <SelectFile
              id="select-logo"
              value={form.logoName}
              placeholder={form.logoName || 'Select Logo'}
              containerStyles="inputHalf"
              onChange={onChangeImage}
              accept="image/*"
              onRemove={onRemoveImage}
              title="Logo"
            />
            <InputColor
              id="input-color"
              title="Brand Color"
              value={form.color}
              onChange={value => onChange('color', value)}
              containerStyles="inputHalf"
            />
          </div>
          <Preview
            logoUrl={form.logoUrl}
            storeName={storeName}
            color={form.color}
          />
        </Loading>
      </Section>
    </Layout>
  );
}
