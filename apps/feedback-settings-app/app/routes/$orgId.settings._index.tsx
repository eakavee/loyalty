import { useCallback, useEffect, useMemo, useState } from 'react';
import { MetaFunction, useFetcher, useLoaderData } from '@remix-run/react';
import {
  InputColor,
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
import { FeedbackLocationSetting, FeedbackSetting } from '~/types/feedback';
import { processAuth } from '~/services/authentication.server';
import { SSO_LOGOUT_URL } from '~/config.server';
import { getLocationsFromOOM } from '~/services/oom.server';
import styles from '../styles/settings.module.css';
import Loading from '~/components/Loading/Loading';
import Preview from '~/components/Preview/Preview';

const COLUMN_WIDTHS = '50px 1fr';
const pageSize = 10;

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
  const { imageData, color, locations, logoUrl, logoName } = body;

  const errMess = await updateFeedbackSetting(orgId, {
    imageData,
    color,
    locations,
    logoUrl,
    logoName,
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
  const [form, setForm] = useState({
    logoUrl: setting?.logoUrl,
    color: setting?.color,
    imageData: '',
    logoName: setting?.logoName,
  });

  const [file, setFile] = useState<File | null>();
  const [searchText, setSearchText] = useState('');
  const [activeLocations, setActiveLocations] = useState<
    Record<string, boolean>
  >({});
  const [currentPage, setCurrentPage] = useState(1);

  const filteredLocations = useMemo(() => {
    return (oomLocations || []).filter(location =>
      location.name?.toLowerCase().includes(searchText.toLowerCase()),
    );
  }, [oomLocations, searchText]);

  const handleToggle = (locationId: string, state: boolean) => {
    setActiveLocations(prevLocations => ({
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

  const onChange = useCallback((key: string, value: string) => {
    setForm(prev => ({
      ...prev,
      [key]: value,
    }));
  }, []);

  const handlerSaveSetting = useCallback(async () => {
    let base64data = '';
    if (file) {
      base64data = await encodeImageToBase64(file);
    }

    const updatedLocations = oomLocations.map(location => {
      return {
        ...locationSettingMaps[location.id],
        id: location.id,
        name: location.name,
        enabled: activeLocations[location.id],
      };
    });

    fetcher.submit(
      {
        ...form,
        imageData: base64data,
        locations: updatedLocations,
        logoName: file?.name as string,
      },
      {
        method: 'POST',
        encType: 'application/json',
      },
    );
  }, [activeLocations, fetcher, file, form, locationSettingMaps, oomLocations]);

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

  const storeName = useMemo(() => oomLocations?.[0]?.name, [oomLocations]);

  useEffect(() => {
    if (setting) {
      const locationMap = (setting.locations || []).reduce((acc, location) => {
        return {
          ...acc,
          [location.id]: location.enabled,
        };
      }, {} as Record<string, boolean>);
      setActiveLocations(locationMap);
    }
  }, [setting]);

  const loading = fetcher.state === 'submitting' || fetcher.state === 'loading';

  const paginatedFeedbacks = filteredLocations.slice(
    (currentPage - 1) * pageSize,
    currentPage * pageSize,
  );

  return (
    <Layout
      title="Settings"
      btnSave={{ action: handlerSaveSetting }}
      org={org}
      user={user}
      logoutUrl={logoutUrl}
    >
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
            const isActive = activeLocations[location.id];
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
                <span>{location.name}</span>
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
              title="Primary Colour"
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
