export type OutputDevice = { deviceId: string; label: string };

// Unidentified devices are left to the operating system's default route.
export function isHeadset(label: string): boolean {
    return /headphones?|headsets?|earbuds?|airpods?|\bwh-?\d|\bwf-?\d|\u043d\u0430\u0443\u0448\u043d\u0438\u043a|\u0433\u0430\u0440\u043d\u0438\u0442\u0443\u0440|buds/i.test(label);
}

export function automaticOutput(devices: OutputDevice[], previous: Set<string>, active: string): string {
    const headsets = devices.filter(device => isHeadset(device.label));
    const connected = headsets.find(device => !previous.has(device.deviceId));
    return connected?.deviceId ?? headsets.find(device => device.deviceId === active)?.deviceId ?? headsets[0]?.deviceId ?? "";
}
