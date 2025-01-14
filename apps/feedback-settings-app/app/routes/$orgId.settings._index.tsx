import { useCallback, useState } from 'react';
import { MetaFunction, useFetcher, useLoaderData } from '@remix-run/react';
import { InputColor, Section, SelectImage } from '@oolio-group/design-ui-react';
import Layout from '../components/Layout/Layout';
import { json, LoaderFunctionArgs, ActionFunction } from '@remix-run/node';
import {
  getFeedbackSetting,
  updateFeedbackSetting,
} from '~/services/feedback.server';
import { jsonWithError, jsonWithSuccess } from 'remix-toast';
import { FeedbackSetting } from '~/types/feedback';
import { processAuth } from '~/services/authentication.server';
import { SSO_LOGOUT_URL } from '~/config.server';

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
  const { org, user } = await processAuth(request);
  const settingRes = await getFeedbackSetting(orgId);
  if (settingRes?.errMes) {
    return jsonWithError(
      {
        setting: {} as FeedbackSetting,
        orgId,
        org,
        user,
        logoutUrl: SSO_LOGOUT_URL,
      },
      settingRes.errMes,
    );
  }
  return json({
    setting: settingRes.data,
    orgId,
    user,
    org,
    logoutUrl: SSO_LOGOUT_URL,
  });
}

export const action: ActionFunction = async ({ request, params }) => {
  const orgId = params.orgId as string;
  const body = await request.json();
  const { imageData, color } = body;
  const errMess = await updateFeedbackSetting(orgId, {
    image_data: imageData,
    color,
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
  const { setting, org, user, logoutUrl } = useLoaderData<typeof loader>();
  const fetcher = useFetcher();
  const [form, setForm] = useState({
    logoUrl: setting.logo_url,
    color: setting.color,
    imageData: '',
  });

  const [file, setFile] = useState<File | null>();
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
    fetcher.submit(
      { ...form, imageData: base64data },
      {
        method: 'POST',
        encType: 'application/json',
      },
    );
  }, [fetcher, file, form]);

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
    onChange('logoUrl', '');
  }, [onChange]);

  return (
    <Layout
      title="Settings"
      btnSave={{ action: handlerSaveSetting }}
      org={org}
      user={user}
      logoutUrl={logoutUrl}
    >
      <Section id="section-settings" title="Locations"></Section>
      <Section id="section-settings" title="Customisation">
        <div className="formRow">
          <SelectImage
            id="select-logo"
            type="banner"
            value={form.logoUrl}
            containerStyles="inputHalf"
            onInput={onChangeImage}
            accept="image/*"
            initials="OOLIO"
            size={{ width: 300, height: 140 }}
            onRemove={onRemoveImage}
          />
        </div>
        <div className="formRow">
          <InputColor
            id="input-color"
            title="Primary Colour"
            value={form.color}
            onChange={value => onChange('color', value)}
            containerStyles="inputHalf"
          />
        </div>
      </Section>
    </Layout>
  );
}
