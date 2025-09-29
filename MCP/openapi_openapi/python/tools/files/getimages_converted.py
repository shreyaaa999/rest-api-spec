"""
MCP tool for Render images of file nodes
"""

import json
import requests
from typing import Dict, Any, Optional


def get_v1_images_file_key(file_key: str, ids: str, version: str, scale: str, format: str, svg_outline_text: str, svg_include_id: str, svg_include_node_id: str, svg_simplify_stroke: str, contents_only: str, use_absolute_bounds: str) -> str:
    """
    Render images of file nodes
    """
    try:
        # Get configuration
        config = get_config()
        
        if not config.base_url or not config.bearer_token:
            return "Error: Missing API configuration. Please set API_BASE_URL and API_BEARER_TOKEN environment variables."
        
        # Build request parameters
        params = {}
        if file_key: params["file_key"] = file_key
        if ids: params["ids"] = ids
        if version: params["version"] = version
        if scale: params["scale"] = scale
        if format: params["format"] = format
        if svg_outline_text: params["svg_outline_text"] = svg_outline_text
        if svg_include_id: params["svg_include_id"] = svg_include_id
        if svg_include_node_id: params["svg_include_node_id"] = svg_include_node_id
        if svg_simplify_stroke: params["svg_simplify_stroke"] = svg_simplify_stroke
        if contents_only: params["contents_only"] = contents_only
        if use_absolute_bounds: params["use_absolute_bounds"] = use_absolute_bounds
        
        # Make API call
        url = f"{config.base_url}/api/unknown"
        
        headers = {
            "Authorization": f"Bearer {config.bearer_token}",
            "Accept": "application/json",
            "Content-Type": "application/json"
        }
        
        response = requests.get(url, headers=headers, params=params)
        
        # Handle HTTP errors
        if response.status_code >= 400:
            try:
                error_data = response.json()
                return f"Failed to format JSON: {json.dumps(error_data, indent=2)}"
            except json.JSONDecodeError:
                return f"Failed to format JSON: {response.text}"
        
        # Parse response
        try:
            result = response.json()
            return json.dumps(result, indent=2)
        except json.JSONDecodeError:
            # Fallback to raw text if JSON parsing fails
            return response.text
            
    except requests.exceptions.ConnectionError as e:
        return f"Request failed: Connection error - {str(e)}"
    except requests.exceptions.Timeout as e:
        return f"Request failed: Request timeout - {str(e)}"
    except requests.exceptions.RequestException as e:
        return f"Request failed: {str(e)}"
    except Exception as e:
        return f"Unexpected error: {str(e)}"


def get_config():
    """Get configuration from environment or config file."""
    import os
    from pathlib import Path
    
    class Config:
        def __init__(self):
            self.base_url = os.getenv("API_BASE_URL")
            self.bearer_token = os.getenv("API_BEARER_TOKEN")
            
            # Try to load from config file if env vars not set
            if not self.base_url or not self.bearer_token:
                config_path = Path.home() / ".api" / "config.json"
                if config_path.exists():
                    with open(config_path, 'r') as f:
                        config_data = json.load(f)
                        self.base_url = self.base_url or config_data.get("baseURL")
                        self.bearer_token = self.bearer_token or config_data.get("bearerToken")
    
    return Config()
