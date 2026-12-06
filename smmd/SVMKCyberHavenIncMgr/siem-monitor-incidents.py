#Code provided by Cyberhaven, this code is not used at SVMK. For guidance purposes only
import argparse
import base64
import copy
import json
import logging
import os
from datetime import datetime, timedelta
import requests

parser = argparse.ArgumentParser(
    description='Fetches Cyberhaven incidents and logs them')
parser.add_argument("auth", help="base64 encoded credentials", type=str)
parser.add_argument(
    "host", help="hostname format `example.com` without protocol", type=str)
parser.add_argument(
    "--replay-old", help="replay already existing incidents", default=False,  action='store_true')
parser.add_argument(
    "--no-verify", help="allow insecure requests", default=False,  action='store_true')

args = parser.parse_args()

AUTH_PATH = "/user-management/auth/token"
ALERTS_PATH = "/v1/risky-dashboard/incident/list-siem"
AUTH = args.auth
HOST = args.host
API_PATH = "https://"+HOST
REPLAY_OLD = args.replay_old
# verify ssl certificate
VERIFY = not args.no_verify

nowTimeISO = datetime.utcnow().isoformat() + "Z"
# if we replay old events then start set day to something in the past
if args.replay_old: 
    nowTimeISO = "2001-01-01T00:00:00Z"

# incidents default request data
incidents_request_data = {
    # amount of entities to fetch
    "page_size": 10,
    "sort_desc": False,
    "sort_by": "event_time",
    "filters": {
         "times_filter": {
            "end_time": "2090-09-01T23:59:59Z",
            "start_time": nowTimeISO
        }
    }
}


logging.basicConfig(level=logging.INFO)


def authenticate_request(base64_creds):
    """request to fetch auth token"""
    creds_json = base64.decodebytes(bytes(base64_creds, 'utf8'))
    creds = json.loads(creds_json)
    r = requests.post(url=API_PATH + AUTH_PATH,
                      verify=VERIFY,
                      data=creds, headers={'HOST': HOST})
    r.raise_for_status()
    return r.content.decode("utf-8")


def incidents_request(token, start_time, size, search_after = ""):
    """
    request to fetch incidents
    token is authentication token returned by auth request
    page_id is pagination cursor
    """
    request_data = copy.deepcopy(incidents_request_data)
    request_data.update({'page_id': search_after, 'page_size': size })
    request_data["filters"]["times_filter"]["start_time"]  = start_time
    auth_header = 'Bearer {}'.format(token)
    r = requests.post(url=API_PATH + ALERTS_PATH, json=request_data,
                      verify=VERIFY,
                      headers={'authorization': auth_header, 'content-type': 'application/json;;charset=UTF-8'})
    if r.status_code == 401:
        print("Not authenticated")
    if r.status_code >= 400:
        print(r.text)
        exit(0)
    json_data = r.json()
    records = json_data.get("incidents", None)
    return {
        'alerts': records,
        'next_page_id': json_data.get('next_page_id', '')
    }

def format_event(event):
    source_edge = event['edge']['source']
    destination_edge = event['edge']['destination']

    eventid = event['id']
    search_name = "Dataset: {}, Category: {}".format(event['category']['name'], event['dataset']['name'])
    file_name = 'none'
    if 'path_basename' in source_edge.keys():
        file_name = source_edge['path_basename']
    source_location = source_edge['location_outline']
    source_type = source_edge['location']
    destination_location = destination_edge['location_outline']
    destination_type = destination_edge['location']
    date = destination_edge['local_time']
    user = destination_edge.get('local_user_name', 'none')
    event_type = destination_edge['event_type']

    hostname = 'none'
    if 'hostname' in destination_edge.keys():
        hostname = destination_edge['hostname']

    return json.dumps({
        'id': eventid,
        'search_name': search_name,
        'file_name': file_name,
        'source_location': source_location,
        'source_type': source_type,
        'destination_location': destination_location,
        'destination_type': destination_type,
        'date': date,
        'user': user,
        'event_type': event_type,
        'hostname': hostname
    })


def log_events(events):
    for event in events:
        data = format_event(event)
        print(data)


class LastIncidentObjectPersisted:
    current = ''
    file = None

    def __init__(self, path):
        self.path = path
        mode = 'r+' if os.path.exists(path) else 'w+'
        self.file = open(path, mode)
        self.current = self.file.read()

    def get(self):
        """return persisted value"""
        strippedValue = self.current.strip()
        data = strippedValue.split("_")
        search_after = ""
        start_time = ""
        if len(data) >= 1:
            start_time = data[0]
        if len(data) == 2:
            search_after = data[1]
        return {
            'search_after': search_after,
            'start_time': start_time
        }

    def set(self, start_time, search_after):
        """set value to file"""
        formatedValue = "{}_{}".format(start_time, search_after)
        self.file.seek(0)
        self.file.truncate(0)
        self.file.write(formatedValue)
        os.fsync(self.file)
        self.current = formatedValue


one_ms = timedelta(0, 0, 1000)

def parse_nano_date(str):
    arr = str.replace("Z", "").split(".")
    d = datetime.fromisoformat(arr[0])
    if(len(arr) > 1):
        ms = int(arr[1][0:6])
        d = d.replace(microsecond=ms)
    return d

def main():
    token = authenticate_request(args.auth)
    script_dir = os.path.realpath(os.path.join(os.getcwd(), os.path.dirname(__file__)))
    last_incident_id_store = LastIncidentObjectPersisted(os.path.join(script_dir, './incidents.state'))
    persisted_value = last_incident_id_store.get()
    if persisted_value['start_time'] == "":
        last_incident_id_store.set(nowTimeISO, '')
        persisted_value['start_time'] = nowTimeISO
    events = incidents_request(token, persisted_value['start_time'], size=30, search_after=persisted_value["search_after"])
    log_events(events["alerts"])
    if  events["next_page_id"] == '' and len(events['alerts']) > 0: 
        # take date, remove Z at the end and add one second and then bring back Z at the end
        # api and python iso formats are different
        # in case we reached end of the list we want to store time of last event and use it in order to continue pagination
        d = parse_nano_date(events['alerts'][-1]['event_time']) + one_ms
        result_date = d.isoformat() + "Z"
        last_incident_id_store.set(result_date, events["next_page_id"])
    else:
        last_incident_id_store.set(persisted_value['start_time'], events["next_page_id"])


if __name__ == '__main__':
    main()
