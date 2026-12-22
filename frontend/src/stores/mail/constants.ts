/**
 * @file constants.ts
 * @description Static mapping constants for the Cubemail mail store.
 */

/**
 * Maps folder names received from the IMAP backend server (localized or system defaults)
 * to simplified routing identifiers utilized on the frontend client.
 */
/**
 * Thunderbird tags: keys 1-5 color a message, as in Thunderbird.
 * The id is the IMAP keyword ($labelN, stored lowercase) so tags survive on the server
 * and are shared with Thunderbird and other IMAP clients.
 */
export interface TagDef {
  /** Tag id: IMAP keyword without the dollar sign ('label1'..'label5') */
  id: string
  /** Keyboard shortcut digit */
  key: string
  /** Italian tag name, as in Thunderbird's Italian version */
  name: string
}

export const TAGS: TagDef[] = [
  { id: 'label1', key: '1', name: 'Importante' },
  { id: 'label2', key: '2', name: 'Lavoro' },
  { id: 'label3', key: '3', name: 'Personale' },
  { id: 'label4', key: '4', name: 'Da fare' },
  { id: 'label5', key: '5', name: 'Dopo' },
]

export const FOLDER_ID_MAP: Record<string, string> = {
  Inbox: 'inbox',
  Starred: 'starred',
  'Sent Items': 'sent',
  Sent: 'sent',
  Drafts: 'drafts',
  Archive: 'archive',
  'Junk Mail': 'junk',
  Junk: 'junk',
  'Deleted Items': 'trash',
  Trash: 'trash',
  INBOX: 'inbox',
}
