---
sidebar_position: 1
---

# Systems Management

Learn how to create and manage systems in My platform.

## Understanding Systems

A **system** in My represents a managed server or device (NethServer or NethSecurity) that:

- Belongs to an organization
- Sends inventory data automatically
- Sends heartbeat signals to indicate it's active
- Can be monitored and managed remotely

### System Lifecycle

```
1. Created by Admin/Support → receives system_secret
2. Not registered yet → system_key is hidden
3. External system registers → system_key becomes visible
4. System sends inventory and heartbeat → monitored status
```

### System Status

| Status | Meaning |
|--------|---------|
| **Unknown** | Created, but has never sent a heartbeat |
| **Active** | Last heartbeat younger than 20 minutes |
| **Inactive** | Last heartbeat older than 20 minutes |
| **Suspended** | Suspended by an administrator; it cannot send data |
| **Unregistered** | The appliance gave up its credentials -- terminal, see [Registration](./registration.md#unregistering-a-system) |
| **Deleted** | Soft-deleted; restorable |

The 20-minute window comes from `HEARTBEAT_TIMEOUT_MINUTES`, and a cron re-evaluates every system every 5 minutes, so the flip to `inactive` is seen 20 to 25 minutes after the last heartbeat. See [Inventory and Heartbeat](./inventory-heartbeat.md#heartbeat-status).

## Creating Systems

### Prerequisites

- You must have **Support** or **Admin** role
- You need a customer organization to associate the system with
- System will be created in "not registered" state

### Create a New System

1. Navigate to **Systems**
2. Click **Create system**
3. Fill in the form:
   - **Name**: Descriptive name for the system (e.g., "Production Server Milan")
   - **Assigned company**: Select the organization the system belongs to. Customers do not see this field: their systems are always assigned to their own organization
   - **Notes** (optional): Additional information
4. Click **Create system**

**Example:**
```
Name: Production Web Server Milano
Assigned company: Pizza Express Milano (Customer)
Notes: Main production server for Milan locations
```

### System Secret

After creation, you will see:

```json
{
  "id": "sys_abc123",
  "name": "Production Web Server Milano",
  "system_key": "",
  "system_secret": "my_a1b2c3.k1l2m3...",
  "status": "unknown",
  "registered_at": null,
  "organization": "Pizza Express Milano"
}
```

:::danger
The `system_secret` is shown **only once** during creation. Copy and save it immediately: you need it to register the system. If you lose it *before* registering, you can regenerate it -- but once the system has registered, regeneration is refused, and the only way forward is a new system.
:::

## Viewing Systems

### System List

Navigate to **Systems** to see:

- System name, with a star to add it to your [favorites](#favorite-systems) and, when it has notes, an icon that shows them on hover (up to 10 lines)
- Type (ns8, nsec, etc.)
- Version, with an update icon when an update is available
- FQDN and IP addresses
- Organization
- Created by
- Status (unknown, active, inactive, suspended, deleted)
- Registration status

### Filtering and Search

Use filters to find specific systems:

- **Search**: free text matched against the system name, system_key, product, status, version, FQDN, IP addresses, creator and organization name
- **Product**: Filter by type (NethServer or NethSecurity)
- **Version**: Filter by system version
- **Organization**: Filter by customer organization
- **Created By**: Filter by user who created the system
- **Add-on**: Filter by purchased add-on (see [Add-ons](../features/entitlements.md))
- **Status**: unknown, active, inactive, suspended, deleted
- **Favorites**: all systems, or only the ones you starred (see [Favorite Systems](#favorite-systems))
- **Sort By**: Name, version, FQDN/IP address, Organization, Created By, Status, Favorite

The **Add-on** menu lists the add-ons held by at least one of your systems, so
an option never comes back empty. Selecting more than one widens the search:
a system matches when it holds any of them. Only add-ons that are valid at that
moment count, so an expired or cancelled one leaves the system out.

### Favorite Systems

Star the systems you work on most to find them quickly. Click the star next to
the system name, in the systems list or in the header of the system page; click
it again to remove the system from your favorites. In the systems list, the
star of a system that is not a favorite shows when you point at its row; the
**Add to favorites** and **Remove from favorites** options of the row's menu
do the same.

- Favorites are personal: each user has their own, and starring a system
  changes nothing for anyone else
- Every user who can see a system can star it, read-only roles included
- Your favorites follow you on every browser and device
- A deleted system leaves your favorites list and comes back when it is
  restored; a destroyed one is removed for good
- While impersonating another user, their favorites are shown but cannot be
  changed

Use the **Favorites** filter to list only your favorites, or sort by
**Favorite** to bring them to the top.

### System Details

Click on a system to view comprehensive information.

#### Opening the System

The button at the top of the page opens the web interface of the system in a
new tab: **Open NethServer**, **Open NethSecurity**, or **Open system** while
the product is not known yet. The addresses come from the latest inventory:

- NethServer: `https://<fqdn>/cluster-admin`
- NethSecurity: the hostname, then the public IP address the firewall goes out
  to the internet with, then the address of each WAN, so that a MultiWAN
  firewall gets one address for each connection. Private addresses, such as a
  WAN behind a NAT router, are left out. Each address is tried on the ports the
  web interface is enabled on, 9090 and 443.

My checks which addresses answer, and the button opens the first one that
does; the others are in **Other addresses**. The check runs from the My
server, not from your browser: when no address answers, an information icon
next to the button explains why, but the button still works, because the
system may open from your network, for example over a VPN. The button is
disabled only while the address is unknown, before the first inventory.

The hostname is the one set on the firewall: when it is a short name, such as
`fw`, or a name that only your internal DNS knows, it opens only from your
network, or not at all. Opening the firewall by IP address works, but the
browser warns that the certificate does not match the address. To open it by
its public name, set the public name as hostname of the firewall, or set the
address in **Web interface URL** when editing the system: a custom address is
then the only one the button opens.

#### Overview Tab

- **Basic Information**:
  - System name
  - System type (auto-detected)
  - Status
  - Version, with an **Update available** badge when the latest inventory reports one (NS8: the leader node; NethSecurity: pending image updates). The same flag is the `update_available` field of `GET /api/systems` and `GET /api/systems/:id`, `null` until an inventory reports it
  - Registration timestamp

- **Network Information**:
  - FQDN (Fully Qualified Domain Name)
  - IPv4 address
  - IPv6 address

- **Authentication**:
  - System key (visible only after registration)
  - Registration status
  - Last authentication time

- **Organization**:
  - Customer name
  - Organization type
  - Organization name

- **Heartbeat Status**:
  - Current status (active/inactive/unknown)
  - Last heartbeat timestamp
  - Last inventory timestamp

- **Audit Trail**:
  - Created by (user name and email)
  - Creation date
  - Deletion date (if soft-deleted)

#### Inventory Tab

View detailed system inventory:

- **Latest Inventory**: Most recent inventory snapshot
- **Inventory History**: All historical inventories with pagination
- **Changes**: List of detected changes between inventories
- **Diff View**: Detailed comparison between inventory versions

See [Inventory and Heartbeat](./inventory-heartbeat.md) for details.

## Managing Systems

### Editing System Information

1. Navigate to the system page
2. Click **Edit**
3. Update the fields:
   - Name
   - Organization
   - Notes
   - Web interface URL, once the first inventory has told the product: the
     address the **Open** button uses. Leave it empty to use the default one,
     which follows the FQDN of later inventories
4. Click **Save system**

:::tip
Changing the **Organization** moves the system to a different owner.
The system's backups, alert history, and inventory follow the new
owner; the previous owner loses access immediately. See
[Reassigning a system to another organization](./org-reassignment.md) for
the full behaviour, who is allowed to do it, and what happens to
silences and app assignments.
:::

### Regenerating System Secret

:::danger Only before registration
The secret can be regenerated **only while the system has not registered yet**.
Once `registered_at` is set, **Regenerate Secret** answers HTTP 409: the
appliance authenticates with the secret it registered with, and there is no way
to install a new one on it from here.
:::

While the system is still unregistered:

1. Navigate to the system page
2. Click **Regenerate Secret** (using the kebab menu)
3. Confirm the action
4. **Copy the new secret immediately** -- it is shown only once
5. Configure the new secret on the external system

The previous secret is invalidated at once.

**When to regenerate:**
- The secret was lost before the system could register
- The secret leaked before being used
- The system was prepared but never deployed, and you want fresh credentials

**If the system is already registered** and its credentials are compromised or
lost, there is no rotation path: create a **new system**, register the machine
with the new secret, then delete the old row. The appliance can also give up its
own credentials from its side -- see [Registration](./registration.md#unregistering-a-system).

### Soft Delete

Soft delete marks a system as deleted without removing data:

1. Navigate to the system details page
2. Click **Delete** (using kebab menu)
3. Confirm the action

**Effects:**
- System marked as "deleted"
- Cannot send inventory or heartbeat
- Hidden from normal views
- Its applications are hidden from lists, totals and organization counters until the system is restored (they are kept, not deleted)
- Can be restored by the Owner organization
- All historical data is preserved

**To view deleted systems** (Owner organization only):
1. Apply filter: Status = Deleted
2. Select the deleted system
3. Click **Restore** to undelete

### Destroy

:::danger
This operation is irreversible!
:::

To destroy a system:
1. Soft delete the system first
2. Navigate to deleted systems view
3. Select the system
4. Click **Destroy**
5. Type system name to confirm
6. Click **Destroy**

**This will remove:**
- System record
- All inventory history
- All heartbeat records
- All change detection data

**This will preserve:**
- Audit logs
- User activity logs

## System Registration

After creating a system, the external system must register itself using the `system_secret`.

### Registration Flow

1. **Admin creates system** → receives `system_secret`
2. **Admin configures external system** with the secret
3. **External system calls registration API** with secret
4. **Platform validates and returns** `system_key`
5. **External system stores** both credentials for future use

See [System Registration](./registration.md) for detailed instructions.

### Registration Status

**Before Registration:**
```json
{
  "system_key": "",
  "registered_at": null,
  "status": "unknown"
}
```

**After Registration:**
```json
{
  "system_key": "NOC-F64B-A989-C9E7-45B9-A55D-59EC-6545-40EE",
  "registered_at": "2025-11-06T10:30:00Z",
  "status": "unknown"
}
```

## System Monitoring

### Dashboard Overview

The [Dashboard](../features/dashboard.md) carries two relevant cards:

- **Systems**: the total across the organizations you can read, with badges for active, inactive and pending that open the list already filtered
- **Alerts**: open alerts across the same scope, with badges by severity

### Exporting System Data

Export system information for reporting:

1. Navigate to **Systems**
2. Apply filters if needed
3. Click **Actions** > **Export**
4. Choose format: CSV or PDF
5. Download the file

## Best Practices

### System Naming

- Use descriptive, consistent names
- Include location if relevant: "Server Milano Nord"
- Include purpose: "Production Web", "Backup Server"
- Avoid special characters
- Keep names under 50 characters

### Organization

- Group systems by customer
- Use custom data for categorization
- Tag systems with environment (prod/staging/dev)
- Document system purpose in notes

### Security

- Store secrets securely (password manager, vault)
- Never share secrets via email
- Revoke secrets immediately if compromised
- Monitor failed authentication attempts

### Monitoring

- Check heartbeat status daily
- Review inventory changes weekly
- Set up alerts for critical systems
- Monitor system versions for updates

## Troubleshooting

### System Not Appearing in List

**Problem:** Expected system is not visible

**Solutions:**
1. Check if system belongs to accessible organization
2. Verify system is not soft-deleted (check deleted filter)
3. Confirm you have Support or Admin role
4. Check if filters are applied
5. Refresh the page

### Cannot Register System

**Problem:** Registration fails with "invalid system secret"

**Solutions:**
1. Verify secret was copied correctly (no extra spaces)
2. Check secret hasn't been regenerated
3. Confirm system is not deleted
4. Ensure system is not already registered
5. See [System Registration Troubleshooting](./registration.md#troubleshooting)

### System Shows as "Inactive"

**Problem:** System heartbeat status is "inactive" (yellow)

**Solutions:**
1. Check if system is actually running
2. Verify network connectivity
3. Check system logs for errors
4. Confirm credentials are correct
5. Test heartbeat endpoint manually
6. See [Inventory and Heartbeat](./inventory-heartbeat.md)

### System_key is Hidden

**Problem:** Cannot see system_key field

**Explanation:**
- system_key is hidden until system is registered
- This is expected behavior for unregistered systems
- Register the system first to reveal system_key

**Solution:**
1. Use system_secret to register the system
2. After registration, system_key becomes visible
3. See [System Registration](./registration.md)

### Lost System Secret

**Problem:** System secret was not saved during creation

**If the system has not registered yet:**
1. Regenerate the system secret
2. Copy the new one immediately
3. Configure the external system with it -- the old secret is invalid at once

**If the system is already registered:**
Regeneration is refused with HTTP 409, and there is no rotation path. Create a
new system, register the machine with its new secret, then delete the old row.

### System Type Not Detected

**Problem:** System type shows as null or unknown

**Explanation:**
- System type is auto-detected from first inventory
- Shows null until first inventory is received

**Solution:**
1. Ensure system is registered
2. Send first inventory from external system
3. Type will be detected automatically
4. See [Inventory and Heartbeat](./inventory-heartbeat.md)

## Next Steps

After creating systems:

- [Register external systems](./registration.md) using system_secret
- [Configure inventory collection](./inventory-heartbeat.md)
- Set up monitoring and alerts
- Review system statistics regularly

## Related Documentation

- [System Registration](./registration.md)
- [Inventory and Heartbeat](./inventory-heartbeat.md)
- [Organizations Management](../platform/organizations.md)
