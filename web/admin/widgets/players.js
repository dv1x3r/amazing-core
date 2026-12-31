import { w2form, w2grid, w2layout, w2utils } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

let selectedPlayerID = null

export function createPlayerLayout() {
  selectedPlayerID = null
  const playerListGrid = new w2grid({
    name: 'playerListGrid',
    header: '<i class="fa fa-users"></i> Players',
    url: {
      get: '/api/v1/player/grid',
    },
    recid: 'id',
    recordHeight: 28,
    multiSelect: false,
    disableCVS: true,
    show: {
      header: true,
      footer: true,
      toolbar: true,
      toolbarAdd: false,
      toolbarEdit: false,
      toolbarDelete: false,
      toolbarSave: false,
      toolbarSearch: true,
      toolbarReload: true,
      searchSave: false,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
        sortable: true,
        searchable: 'int',
      },
      {
        field: 'oid',
        text: 'Player OID',
        size: '160px',
        render: 'text',
        info: {
          fields: {
            'OID': 'oid:text',
            'OID Values': 'oid_str:text',
          },
        },
        sortable: true,
        searchable: 'text',
      },
      {
        field: 'username',
        text: 'Username',
        size: '135px',
        render: 'text',
        sortable: true,
        searchable: 'text',
      },
      {
        field: 'created_at',
        text: 'Created Date',
        size: '135px',
        render: 'datetime',
        hidden: true,
        sortable: true,
      },
    ],
    defaultOperator: {
      'text': 'contains',
    },
    sortData: [
      { field: 'oid', direction: 'desc' },
    ],
    onSelect: async function(event) {
      await event.complete
      const selection = event.owner.getSelection()
      selectedPlayerID = selection.length == 1 ? selection[0] : null
      renderActiveTab()
    },
    onDelete: function(event) { event.preventDefault() },
  })

  const subLayout = new w2layout({
    name: 'playerSubLayout',
    padding: 5,
    panels: [
      {
        type: 'main',
        html: createPlayerDetailsForm(),
        tabs: {
          active: 'details',
          tabs: [
            { id: 'details', text: 'Details' },
            { id: 'avatars', text: 'Avatars' },
            { id: 'outfits', text: 'Outfits' },
            { id: 'items', text: 'Items' },
            { id: 'mazes', text: 'Mazes' },
            { id: 'buildings', text: 'Buildings' },
            { id: 'npcs', text: 'NPCs' },
            { id: 'quests', text: 'Quests' },
          ],
          onClick(event) {
            renderActiveTab(event.target)
          }
        }
      },
    ],
    onDestroy: function() {
      if (subLayout.get('main').html.destroy) {
        subLayout.get('main').html.destroy()
      }
    },
  })

  function renderActiveTab(tabID = subLayout.get('main').tabs.active) {
    if (subLayout.get('main').html.destroy) {
      subLayout.get('main').html.destroy()
    }
    switch (tabID) {
      case 'details':
        subLayout.html('main', createPlayerDetailsForm())
        break
      case 'avatars':
        subLayout.html('main', createPlayerAvatarsGrid())
        break
      case 'outfits':
        subLayout.html('main', createPlayerOutfitsGrid())
        break
      case 'items':
        subLayout.html('main', createPlayerItemsGrid())
        break
      case 'mazes':
        subLayout.html('main', createPlayerMazesGrid())
        break
      case 'buildings':
        subLayout.html('main', createPlayerBuildingsGrid())
        break
      case 'npcs':
        subLayout.html('main', createPlayerNPCsGrid())
        break
      case 'quests':
        subLayout.html('main', createPlayerQuestsGrid())
        break
    }
  }

  return new w2layout({
    name: 'playerLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '350px', resizable: true, html: playerListGrid },
      { type: 'main', size: '100%', html: subLayout },
    ],
    onDestroy: function() {
      playerListGrid.destroy()
      subLayout.destroy()
    },
  })
}

function createPlayerDetailsForm() {
  return new w2form({
    name: 'playerDetailsForm',
    url: '/api/v1/player/form',
    recid: selectedPlayerID,
    focus: -1,
    fields: [
      {
        field: 'id',
        type: 'text',
        html: {
          label: 'ID',
          attr: 'style="width:100%;" readonly',
          span: 6,
          column: 0,
          group: 'System',
        },
      },
      {
        field: 'oid',
        type: 'text',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Player OID',
          attr: 'style="width:100%;" placeholder="Automatic"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'created_at',
        type: 'datetime',
        html: {
          label: 'Created Date',
          attr: 'style="width:100%;" readonly',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'username',
        type: 'text',
        required: true,
        disabled: selectedPlayerID == null,
        html: {
          label: 'Username',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
          group: 'Details',
        },
      },
      {
        field: 'family_name',
        type: 'text',
        required: true,
        disabled: selectedPlayerID == null,
        html: {
          label: 'Family Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'max_outfits',
        type: 'int',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Max Outfits',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'wheel_spins_from',
        type: 'datetime',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Wheel Timer Start',
          attr: 'style="width:100%;" placeholder="All spins"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'xp',
        type: 'int',
        disabled: selectedPlayerID == null,
        html: {
          label: 'XP',
          attr: 'style="width:100%;"',
          span: 6,
          column: 1,
          group: 'Progress',
        },
      },
      {
        field: 'coins',
        type: 'int',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Coins',
          attr: 'style="width:100%;"',
          span: 6,
          column: 1,
        },
      },
      {
        field: 'epoints',
        type: 'int',
        disabled: selectedPlayerID == null,
        html: {
          label: 'ePoints',
          attr: 'style="width:100%;"',
          span: 6,
          column: 1,
        },
      },
      {
        field: 'is_tutorial_completed',
        type: 'checkbox',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Tutorial Completed',
          span: 6,
          column: 1,
          group: 'Flags',
        },
      },
      {
        field: 'is_chat_allowed',
        type: 'checkbox',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Chat Allowed',
          span: 6,
          column: 1,
        },
      },
      {
        field: 'is_qa',
        type: 'checkbox',
        disabled: selectedPlayerID == null,
        html: {
          label: 'Is QA',
          span: 6,
          column: 1,
        },
      },
    ],
    toolbar: {
      items: [
        {
          id: 'save',
          type: 'button',
          text: 'Save',
          icon: 'fa fa-floppy-disk',
          disabled: selectedPlayerID == null,
          onClick: async event => {
            await event.owner.owner.save()
            w2utils.notify('Your changes have been saved.', { timeout: 5000 })
          },
        },
      ],
    },
    onLoad: function(event) { helpers.formatFormDates(event) },
    onSubmit: function(event) { helpers.parseFormDates(event) },
  })
}

function createPlayerAvatarsGrid() {
  return new w2grid({
    name: 'playerAvatarGrid',
    url: {
      get: '/api/v1/player/:id/avatar/grid',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'oid',
        text: 'Player Avatar OID',
        size: '160px',
        render: 'text',
        info: {
          fields: {
            'OID': 'oid:text',
            'OID Values': 'oid_str:text',
          },
        },
        hidden: true,
      },
      {
        field: 'name',
        text: 'Player Avatar',
        size: '200px',
        render: 'text',
      },
      {
        field: 'avatar',
        text: 'Avatar',
        size: '200px',
        render: 'text',
      },
      {
        field: 'outfit_no',
        text: 'Outfit No',
        size: '80px',
        render: 'int',
      },
      {
        field: 'is_active',
        text: 'Active',
        size: '70px',
        render: 'toggle',
      },
    ],
    onDelete: function(event) { event.preventDefault() },
  })
}

function createPlayerOutfitsGrid() {
  return new w2grid({
    name: 'playerOutfitGrid',
    url: {
      get: '/api/v1/player/:id/outfit/grid',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'oid',
        text: 'Player Outfit OID',
        size: '160px',
        render: 'text',
        info: {
          fields: {
            'OID': 'oid:text',
            'OID Values': 'oid_str:text',
          },
        },
        hidden: true,
      },
      {
        field: 'player_avatar',
        text: 'Player Avatar',
        size: '200px',
        render: 'text',
      },
      {
        field: 'outfit_no',
        text: 'Outfit No',
        size: '80px',
        render: 'int',
      },
    ],
    onDelete: function(event) { event.preventDefault() },
  })
}

function createPlayerItemsGrid() {
  return new w2grid({
    name: 'playerItemGrid',
    url: {
      get: '/api/v1/player/:id/item/grid',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'oid',
        text: 'Player Item OID',
        size: '160px',
        render: 'text',
        info: {
          fields: {
            'OID': 'oid:text',
            'OID Values': 'oid_str:text',
          },
        },
        hidden: true,
      },
      {
        field: 'item',
        text: 'Item',
        size: '220px',
        render: 'text',
      },
      {
        field: 'player_outfit',
        text: 'Player Outfit',
        size: '220px',
        render: 'text',
      },
      {
        field: 'avatar_slot',
        text: 'Avatar Slot',
        size: '150px',
        render: 'text',
      },
      {
        field: 'quantity',
        text: 'Quantity',
        size: '70px',
        render: 'int',
      },
      {
        field: 'maze',
        text: 'Placed In',
        size: '220px',
        render: 'text',
      },
      {
        field: 'position',
        text: 'Position',
        size: '150px',
        render: 'text',
      },
      {
        field: 'rotation',
        text: 'Rotation',
        size: '150px',
        render: 'text',
        hidden: true,
      },
      {
        field: 'parent',
        text: 'Attached To',
        size: '220px',
        render: 'text',
      },
      {
        field: 'ordinal',
        text: 'Mount',
        size: '60px',
        render: 'int',
      },
    ],
    onDelete: function(event) { event.preventDefault() },
  })
}

function createPlayerMazesGrid() {
  return new w2grid({
    name: 'playerMazeGrid',
    url: {
      get: '/api/v1/player/:id/maze/grid',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'oid',
        text: 'Player Maze OID',
        size: '160px',
        render: 'text',
        info: {
          fields: {
            'OID': 'oid:text',
            'OID Values': 'oid_str:text',
          },
        },
        hidden: true,
      },
      {
        field: 'house',
        text: 'House',
        size: '220px',
        render: 'text',
      },
      {
        field: 'interior',
        text: 'Interior Container',
        size: '220px',
        render: 'text',
      },
      {
        field: 'items',
        text: 'Placed Items',
        size: '100px',
        render: 'int',
      },
    ],
    onDelete: function(event) { event.preventDefault() },
  })
}

function createPlayerBuildingsGrid() {
  return new w2grid({
    name: 'playerBuildingGrid',
    url: {
      get: '/api/v1/player/:id/building/grid',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'building',
        text: 'Building',
        size: '220px',
        render: 'text',
      },
      {
        field: 'stage',
        text: 'Stage',
        size: '60px',
        render: 'int',
      },
    ],
    onDelete: function(event) { event.preventDefault() },
  })
}

function createPlayerNPCsGrid() {
  return new w2grid({
    name: 'playerNPCGrid',
    url: {
      get: '/api/v1/player/:id/npc/grid',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'npc',
        text: 'NPC',
        size: '200px',
        render: 'text',
      },
      {
        field: 'points',
        text: 'NPC Points',
        size: '80px',
        render: 'int',
      },
      {
        field: 'is_friend',
        text: 'Friend',
        size: '70px',
        render: 'toggle',
      },
      {
        field: 'created_at',
        text: 'Created Date',
        size: '135px',
        render: 'datetime',
      },
    ],
    onDelete: function(event) { event.preventDefault() },
  })
}

function createPlayerQuestsGrid() {
  return new w2grid({
    name: 'playerQuestGrid',
    url: {
      get: '/api/v1/player/:id/quest/grid',
    },
    routeData: { id: selectedPlayerID ?? 0 },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      footer: true,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'oid',
        text: 'Player Quest OID',
        size: '160px',
        render: 'text',
        info: {
          fields: {
            'OID': 'oid:text',
            'OID Values': 'oid_str:text',
          },
        },
        hidden: true,
      },
      {
        field: 'npc',
        text: 'NPC',
        size: '200px',
        render: 'text',
      },
      {
        field: 'quest',
        text: 'Quest',
        size: '220px',
        render: 'text',
      },
      {
        field: 'state',
        text: 'State',
        size: '150px',
        render: 'text',
      },
      {
        field: 'progress',
        text: 'Progress',
        size: '80px',
        render: 'text',
      },
      {
        field: 'item',
        text: 'Reward Item',
        size: '220px',
        render: 'text',
      },
      {
        field: 'created_at',
        text: 'Created Date',
        size: '135px',
        render: 'datetime',
      },
      {
        field: 'completed_at',
        text: 'Completed Date',
        size: '135px',
        render: 'datetime',
      },
    ],
    onDelete: function(event) { event.preventDefault() },
  })
}

